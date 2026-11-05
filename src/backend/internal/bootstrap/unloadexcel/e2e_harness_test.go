package unloadexcel_test

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	analyticsadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/analytics"
	s3adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/analyticsservice"
	buildanalytics "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/build_analytics"
	unloadexcel "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/exports"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/migrations"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
)

const (
	e2eDSNEnv        = "ADALQARAU_EXPORTS_INTEGRATION_DSN"
	e2eClickHouseEnv = "ANALYTICS_TEST_CLICKHOUSE_ADDR"
	e2eS3EndpointEnv = "RUSTFS_INTEGRATION_ENDPOINT"
	e2eS3AccessEnv   = "RUSTFS_INTEGRATION_ACCESS_KEY"
	e2eS3SecretEnv   = "RUSTFS_INTEGRATION_SECRET_KEY"
	e2eToken         = "export-e2e-token-with-at-least-32-characters"
	e2eDeadline      = 5 * time.Minute
	e2eTelegramID    = int64(700700)
)

// e2eRig is one analytics service on ClickHouse, one migrated PostgreSQL
// database, and one bucket, with the worker production builds on top of them.
// Nothing on the data path is a fake. The worker reaches analytics and object
// storage through a TCP relay a test can cut, as a network or a crash would;
// the fixtures use their own direct client.
type e2eRig struct {
	t             *testing.T
	ctx           context.Context
	pool          *pgxpool.Pool
	queries       *db.Queries
	store         *exports.Store
	cfg           *config.Config
	analytics     *analyticsadapter.Client
	rawS3         *awss3.Client
	bucket        string
	analyticsLink *tcpRelay
	s3Link        *tcpRelay
	telegram      *recordingTelegram
	queue         *e2eQueue
	worker        *exports.Service
	api           *exports.Handler
	spoolDir      string
	owner         int32
}

func requireE2EEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{e2eDSNEnv, e2eClickHouseEnv, e2eS3EndpointEnv, e2eS3AccessEnv, e2eS3SecretEnv} {
		if os.Getenv(name) == "" {
			t.Skip(name + " is not set")
		}
	}
}

func newE2ERig(t *testing.T) *e2eRig {
	t.Helper()
	requireE2EEnv(t)
	rig := &e2eRig{
		t: t, ctx: context.Background(), telegram: &recordingTelegram{}, queue: &e2eQueue{}, spoolDir: t.TempDir(),
	}
	rig.startPostgres()
	rig.startAnalytics()
	rig.startObjectStorage()
	rig.cfg = rig.workerConfig()
	rig.worker = rig.buildWorker()
	rig.api = rig.buildAPI()
	return rig
}

// startPostgres creates a private database, because reconciliation sees every
// row of unload_requests, and applies the migrations the production migrator applies.
func (r *e2eRig) startPostgres() {
	t := r.t
	dsn := os.Getenv(e2eDSNEnv)
	name := "export_e2e_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin, err := pgx.Connect(r.ctx, dsn)
	require.NoError(t, err)
	_, err = admin.Exec(r.ctx, "CREATE DATABASE "+name)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, dropErr := admin.Exec(r.ctx, "DROP DATABASE "+name+" WITH (FORCE)")
		require.NoError(t, dropErr)
		_ = admin.Close(r.ctx)
	})

	parsed, err := url.Parse(dsn)
	require.NoError(t, err)
	parsed.Path = "/" + name
	migration, err := migrations.ConfigFromEnv(parsed.String())
	require.NoError(t, err)
	migration.Path = filepath.Join("..", "..", "..", "migrations")
	require.NoError(t, migrations.Run(r.ctx, migration))

	r.pool, err = pgxpool.New(r.ctx, parsed.String())
	require.NoError(t, err)
	t.Cleanup(r.pool.Close)
	r.queries = db.New(r.pool)
	r.store = exports.NewStore(r.pool, r.queries, func(tx pgx.Tx) exports.Queries { return r.queries.WithTx(tx) })

	require.NoError(t, r.pool.QueryRow(r.ctx,
		`INSERT INTO users (username, telegram_id, provider) VALUES ('e2e-owner', $1, 'e2e') RETURNING id`, e2eTelegramID).Scan(&r.owner))
}

func (r *e2eRig) startAnalytics() {
	t := r.t
	options := chtest.Options(t)
	listener, err := new(net.ListenConfig).Listen(r.ctx, "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	serveCtx, stop := context.WithCancel(r.ctx)
	stopped := make(chan error, 1)
	go func() {
		stopped <- analyticsservice.Serve(serveCtx, analyticsservice.Config{
			AuthToken: e2eToken, ClickHouseAddr: options.Addr, ClickHouseUser: options.Username,
			ClickHousePassword: options.Password, ClickHouseDatabase: options.Database,
			BuildRetention: 2, OpenBuildTTL: time.Hour, ShutdownTimeout: 20 * time.Second,
		}, slog.New(slog.DiscardHandler), listener)
	}()
	t.Cleanup(func() {
		stop()
		require.NoError(t, <-stopped)
	})
	address := listener.Addr().String()
	r.analytics, err = analyticsadapter.NewClient("http://"+address, e2eToken)
	require.NoError(t, err)
	// A service stopped while it still migrates reports that as a failure.
	require.Eventually(t, func() bool {
		_, readyErr := r.analytics.Pinned(r.ctx)
		return readyErr == nil
	}, 30*time.Second, 10*time.Millisecond)
	r.analyticsLink = newTCPRelay(t, address)
}

func (r *e2eRig) startObjectStorage() {
	t := r.t
	endpoint := os.Getenv(e2eS3EndpointEnv)
	parsed, err := url.Parse(endpoint)
	require.NoError(t, err)
	accessKey, secretKey := os.Getenv(e2eS3AccessEnv), os.Getenv(e2eS3SecretEnv)
	awsCfg, err := awsconfig.LoadDefaultConfig(r.ctx, awsconfig.WithRegion("us-east-1"),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")))
	require.NoError(t, err)
	r.rawS3 = awss3.NewFromConfig(awsCfg, func(options *awss3.Options) {
		options.BaseEndpoint = aws.String(endpoint)
		options.UsePathStyle = true
	})
	r.bucket = "export-e2e-" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	_, err = r.rawS3.CreateBucket(r.ctx, &awss3.CreateBucketInput{Bucket: aws.String(r.bucket)})
	require.NoError(t, err)
	t.Cleanup(func() {
		for _, key := range r.objectKeys("") {
			_, _ = r.rawS3.DeleteObject(r.ctx, &awss3.DeleteObjectInput{Bucket: aws.String(r.bucket), Key: aws.String(key)})
		}
		_, _ = r.rawS3.DeleteBucket(r.ctx, &awss3.DeleteBucketInput{Bucket: aws.String(r.bucket)})
	})
	r.s3Link = newTCPRelay(t, parsed.Host)
}

func (r *e2eRig) workerConfig() *config.Config {
	cfg := &config.Config{}
	cfg.AuthSecretKey = "export-e2e-secret"
	cfg.Telegram.ChatId = "-100"
	cfg.Analytics.Url = "http://" + r.analyticsLink.address()
	cfg.Analytics.AuthToken = e2eToken
	cfg.ObjectStorage = config.ObjectStorage{
		AccessKey: os.Getenv(e2eS3AccessEnv), SecretKey: os.Getenv(e2eS3SecretEnv),
		Endpoint: "http://" + r.s3Link.address(), PublicUrl: os.Getenv(e2eS3EndpointEnv),
		Bucket: r.bucket, StagingLifecycleDays: "1",
	}
	cfg.SuspiciousContracts.FinalStatusIds = []int{330, 340, 375, 390, 456, 460}
	cfg.SuspiciousContracts.PreventiveStatusIds = []int{190, 290, 310, 345, 450, 455}
	cfg.Exports.AllIndicatorsSnapshotDeadline = e2eDeadline.String()
	cfg.Exports.Spool.Directory = r.spoolDir
	cfg.Exports.Spool.PerExportMaxBytes = strconv.FormatInt(2<<30, 10)
	cfg.Exports.Spool.GlobalMaxBytes = strconv.FormatInt(4<<30, 10)
	cfg.Exports.Spool.MinFreeBytes = "1"
	cfg.Exports.Spool.MaxConcurrent = "2"
	return cfg
}

// workerWithDeadline is a worker configured with a shorter snapshot deadline.
func (r *e2eRig) workerWithDeadline(deadline time.Duration) *exports.Service {
	r.t.Helper()
	previous := r.cfg.Exports.AllIndicatorsSnapshotDeadline
	defer func() { r.cfg.Exports.AllIndicatorsSnapshotDeadline = previous }()
	r.cfg.Exports.AllIndicatorsSnapshotDeadline = deadline.String()
	return r.buildWorker()
}

// spoolContents lists what an export left in the spool directory.
func (r *e2eRig) spoolContents() ([]string, error) {
	entries, err := os.ReadDir(r.spoolDir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), ".adalqarau-spool.lock") {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

func (r *e2eRig) buildWorker() *exports.Service {
	r.t.Helper()
	return r.buildWorkerOn(func(storage exports.S3) exports.S3 { return storage })
}

func (r *e2eRig) buildWorkerOn(wrapStorage func(exports.S3) exports.S3) *exports.Service {
	r.t.Helper()
	worker, err := unloadexcel.BuildWorkerWithTelegram(r.ctx, r.cfg, unloadexcel.Dependencies{
		Logger: slog.New(slog.DiscardHandler), TxSource: r.pool, Queries: r.queries, Queue: r.queue,
	}, r.telegram, wrapStorage)
	require.NoError(r.t, err)
	return worker
}

// buildAPI is the API process's side of an export: it creates requests and
// signs download links without the worker's dependencies.
func (r *e2eRig) buildAPI() *exports.Handler {
	r.t.Helper()
	client, err := s3adapter.NewClient(r.ctx, slog.New(slog.DiscardHandler), &r.cfg.ObjectStorage)
	require.NoError(r.t, err)
	service, err := exports.NewService(exports.ServiceDependencies{
		Logger: slog.New(slog.DiscardHandler), Repository: r.store, Queue: r.queue,
		Storage: s3adapter.NewAdapter(client, r.cfg.ObjectStorage.PublicUrl, r.bucket),
	})
	require.NoError(r.t, err)
	return exports.NewHandler(slog.New(slog.DiscardHandler), service)
}

// userContext is what authentication puts on a request. No regions means every
// region.
func (r *e2eRig) userContext(regions region.Regions) context.Context {
	return r.contextOf(r.owner, "e2e-owner", regions)
}

func (r *e2eRig) contextOf(id int32, username string, regions region.Regions) context.Context {
	return authctx.SetContextInfo(r.ctx, authctx.ContextInfo{
		UserID: id, Username: username, Name: username, Regions: regions, Roles: auth.UserRoles{auth.UserRoleUser},
	})
}

// requestUnload goes through the handler the API serves.
func (r *e2eRig) requestUnload(regions region.Regions, indicator pb.Indicator, request *pb.Request) int64 {
	r.t.Helper()
	response, err := r.api.CreateUnload(r.userContext(regions), connect.NewRequest(&pb.CreateUnloadRequest{
		Author: "e2e-owner", Indicator: indicator, Request: request,
	}))
	require.NoError(r.t, err)
	return response.Msg.GetUnloadId()
}

// unloadRow is what the row of unload_requests says about an unload, and how
// many attempts River made at it.
type unloadRow struct {
	Status     export.Status
	Attempts   int
	LastError  string
	OutputKey  string
	StagingKey string
	LeaseToken string
}

func (r *e2eRig) row(id int64) unloadRow {
	r.t.Helper()
	var row unloadRow
	var status int32
	var lastError, outputKey, stagingKey, lease *string
	require.NoError(r.t, r.pool.QueryRow(r.ctx, `
		SELECT status, last_error, output_key, staging_key, lease_token
		FROM unload_requests WHERE id = $1`, id).
		Scan(&status, &lastError, &outputKey, &stagingKey, &lease))
	row.Status = export.Status(status)
	row.Attempts = r.queue.attempts(id)
	row.LastError, row.OutputKey = deref(lastError), deref(outputKey)
	row.StagingKey, row.LeaseToken = deref(stagingKey), deref(lease)
	return row
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// process does what River would by now: it reconciles objects, as the periodic
// job does, then runs every job that is due once, including those an earlier
// job scheduled. A job's failure is on its row, so its error is not this
// test's concern.
func (r *e2eRig) process() {
	r.t.Helper()
	_ = r.worker.ReconcileObjects(r.ctx)
	r.queue.runDue(r.ctx, r.worker)
}

// e2eQueue stands in for River: it records the jobs the export schedules and
// counts their attempts as River would. A retry is due at once, and a job
// scheduled in a transaction that rolled back finds nothing to do.
type e2eQueue struct {
	mu   sync.Mutex
	jobs []*e2eJob
}

type e2eJob struct {
	kind        string
	unloadID    int64
	attempt     int
	maxAttempts int
	finished    bool
}

const (
	e2eExportJob        = "export_unload"
	e2eCreatedNoticeJob = "notify_unload_created"
	e2eFailedNoticeJob  = "notify_unload_failed"
)

func (q *e2eQueue) add(kind string, unloadID int64, maxAttempts int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobs = append(q.jobs, &e2eJob{kind: kind, unloadID: unloadID, maxAttempts: maxAttempts})
}

func (q *e2eQueue) EnqueueUnloadTx(_ context.Context, _ pgx.Tx, unloadID int64) error {
	q.add(e2eExportJob, unloadID, exports.UnloadMaxAttempts)
	q.add(e2eCreatedNoticeJob, unloadID, exports.NotificationMaxAttempts)
	return nil
}

func (q *e2eQueue) EnqueueFailureNotificationTx(_ context.Context, _ pgx.Tx, unloadID int64) error {
	q.add(e2eFailedNoticeJob, unloadID, exports.NotificationMaxAttempts)
	return nil
}

// next returns the first due job not run in this pass.
func (q *e2eQueue) next(ran map[*e2eJob]bool) *e2eJob {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, job := range q.jobs {
		if !job.finished && !ran[job] {
			ran[job] = true
			job.attempt++
			return job
		}
	}
	return nil
}

func (q *e2eQueue) runDue(ctx context.Context, worker *exports.Service) {
	ran := map[*e2eJob]bool{}
	for job := q.next(ran); job != nil; job = q.next(ran) {
		var err error
		switch job.kind {
		case e2eExportJob:
			err = worker.ProcessUnload(ctx, job.unloadID, job.attempt >= job.maxAttempts)
		case e2eCreatedNoticeJob:
			err = worker.NotifyUnloadCreated(ctx, job.unloadID)
		case e2eFailedNoticeJob:
			err = worker.NotifyUnloadFailed(ctx, job.unloadID)
		}
		q.mu.Lock()
		job.finished = err == nil || job.attempt >= job.maxAttempts
		q.mu.Unlock()
	}
}

// discard is River's rescuer giving up on the export job of a request whose
// last attempt died: it never calls the worker again.
func (q *e2eQueue) discard(unloadID int64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, job := range q.jobs {
		if job.kind == e2eExportJob && job.unloadID == unloadID {
			job.attempt, job.finished = job.maxAttempts, true
		}
	}
}

// attempts is how many attempts River made at a request's export.
func (q *e2eQueue) attempts(unloadID int64) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, job := range q.jobs {
		if job.kind == e2eExportJob && job.unloadID == unloadID {
			return job.attempt
		}
	}
	return 0
}

// download fetches a finished export the way a browser does and opens it.
func (r *e2eRig) download(regions region.Regions, id int64) *excelize.File {
	r.t.Helper()
	response, err := r.api.DownloadUnload(r.userContext(regions), connect.NewRequest(&pb.DownloadUnloadRequest{UnloadId: id}))
	require.NoError(r.t, err)
	link := response.Msg.GetUrl()
	require.NotEmpty(r.t, link)
	request, err := http.NewRequestWithContext(r.ctx, http.MethodGet, link, http.NoBody)
	require.NoError(r.t, err)
	result, err := http.DefaultClient.Do(request)
	require.NoError(r.t, err)
	defer result.Body.Close()
	require.Equal(r.t, http.StatusOK, result.StatusCode)
	file, err := excelize.OpenReader(result.Body)
	require.NoError(r.t, err)
	r.t.Cleanup(func() { _ = file.Close() })
	return file
}

func (r *e2eRig) objectKeys(prefix string) []string {
	r.t.Helper()
	var keys []string
	input := &awss3.ListObjectsV2Input{Bucket: aws.String(r.bucket)}
	if prefix != "" {
		input.Prefix = aws.String(prefix)
	}
	pager := awss3.NewListObjectsV2Paginator(r.rawS3, input)
	for pager.HasMorePages() {
		page, err := pager.NextPage(r.ctx)
		require.NoError(r.t, err)
		for _, object := range page.Contents {
			keys = append(keys, aws.ToString(object.Key))
		}
	}
	return keys
}

// stepParams are the production parameters of a build at the given time.
func stepParams(t *testing.T, at time.Time) analyticsadapter.StepParams {
	t.Helper()
	score := config.ConfigSuspiciousContractsScore{}
	score.Weights.LowCompetition, score.Weights.FragmentationRisk = 25, 25
	score.Weights.LinkConcentration, score.Weights.DumpingEarlySumIncrease = 25, 25
	score.Thresholds.High, score.Thresholds.Medium = 70, 40
	params, err := buildanalytics.StepParams(buildanalytics.StepInputs{
		Business: serviceconfig.DefaultBusinessConfig(),
		Keyed: map[string]float64{
			serviceconfig.KeySeasonalYearEndMinTotalSum:            serviceconfig.DefaultSeasonalYearEndMinTotalSum,
			serviceconfig.KeySeasonalYearEndMinPaymentCount:        serviceconfig.DefaultSeasonalYearEndMinPaymentCount,
			serviceconfig.KeySeasonalYearEndDecemberShareThreshold: serviceconfig.DefaultSeasonalYearEndDecemberShareThreshold,
			serviceconfig.KeyDuplicatePlanCostsMinDuplicateCount:   serviceconfig.DefaultDuplicatePlanCostsMinDuplicateCount,
			serviceconfig.KeyUnitQuantityAnomalyMinGroupSize:       serviceconfig.DefaultUnitQuantityAnomalyMinGroupSize,
			serviceconfig.KeyUnitQuantityAnomalyZscoreThreshold:    serviceconfig.DefaultUnitQuantityAnomalyZscoreThreshold,
		},
		Score: score, Occurrence: at,
	})
	require.NoError(t, err)
	return params
}

func (r *e2eRig) publishBuild(buildID string) {
	r.t.Helper()
	require.NoError(r.t, r.analytics.RunBuild(r.ctx, buildID, stepParams(r.t, time.Now())))
}

// sheet returns a sheet's rows as stored, without number formats applied.
func sheet(t *testing.T, file *excelize.File, name string) [][]string {
	t.Helper()
	rows, err := file.GetRows(name, excelize.Options{RawCellValue: true})
	require.NoError(t, err)
	return rows
}

// recordingTelegram stands in for the Telegram HTTP client only; the service
// above it decides who hears what, from the users table.
type recordingTelegram struct {
	mu       sync.Mutex
	direct   []directMessage
	channels []string
	// refuse fails direct messages while set.
	refuse error
}

type directMessage struct {
	chatID int64
	text   string
}

func (n *recordingTelegram) SendMessage(_ context.Context, text string, _ *int) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.channels = append(n.channels, text)
	return nil
}

func (n *recordingTelegram) SendMessageToChat(_ context.Context, chatID int64, text string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.refuse != nil {
		return n.refuse
	}
	n.direct = append(n.direct, directMessage{chatID: chatID, text: text})
	return nil
}

func (n *recordingTelegram) SendMessageWithFormat(ctx context.Context, text string, topicID *int, _ string) error {
	return n.SendMessage(ctx, text, topicID)
}

func (n *recordingTelegram) setRefusal(err error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.refuse = err
}

func (n *recordingTelegram) directMessages() []directMessage {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]directMessage(nil), n.direct...)
}

// tcpRelay forwards connections to a service so a test can sever them.
type tcpRelay struct {
	listener net.Listener
	target   string
	down     atomic.Bool
	delay    atomic.Int64
	writes   atomic.Int64
	hook     atomic.Pointer[func(int64)]

	mu    sync.Mutex
	conns map[net.Conn]struct{}
	wg    sync.WaitGroup
}

func newTCPRelay(t *testing.T, target string) *tcpRelay {
	t.Helper()
	listener, err := new(net.ListenConfig).Listen(context.Background(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	relay := &tcpRelay{listener: listener, target: target, conns: make(map[net.Conn]struct{})}
	relay.wg.Add(1)
	go relay.serve()
	t.Cleanup(func() {
		_ = listener.Close()
		relay.sever()
		relay.wg.Wait()
	})
	return relay
}

func (l *tcpRelay) address() string { return l.listener.Addr().String() }

func (l *tcpRelay) serve() {
	defer l.wg.Done()
	for {
		client, err := l.listener.Accept()
		if err != nil {
			return
		}
		if l.down.Load() {
			_ = client.Close()
			continue
		}
		upstream, err := new(net.Dialer).DialContext(context.Background(), "tcp", l.target)
		if err != nil {
			_ = client.Close()
			continue
		}
		l.mu.Lock()
		l.conns[client] = struct{}{}
		l.conns[upstream] = struct{}{}
		l.mu.Unlock()
		l.wg.Add(2)
		go l.pipe(upstream, client, true)
		go l.pipe(client, upstream, false)
	}
}

// pipe copies one direction until either side closes. Each client write counts
// as traffic: the hook sees it and the delay applies to it.
func (l *tcpRelay) pipe(dst, src net.Conn, fromClient bool) {
	defer l.wg.Done()
	defer func() {
		l.mu.Lock()
		delete(l.conns, dst)
		delete(l.conns, src)
		l.mu.Unlock()
		_ = dst.Close()
		_ = src.Close()
	}()
	buffer := make([]byte, 64*1024)
	for {
		n, err := src.Read(buffer)
		if n > 0 {
			if fromClient {
				seen := l.writes.Add(1)
				if hook := l.hook.Load(); hook != nil {
					(*hook)(seen)
				}
				if delay := l.delay.Load(); delay > 0 {
					time.Sleep(time.Duration(delay))
				}
			}
			if _, writeErr := dst.Write(buffer[:n]); writeErr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// sever closes every open connection.
func (l *tcpRelay) sever() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for conn := range l.conns {
		_ = conn.Close()
	}
}

// cut takes the service down for the worker: connections die and new ones are
// refused until restore.
func (l *tcpRelay) cut() {
	l.down.Store(true)
	l.sever()
}

func (l *tcpRelay) restore() {
	l.down.Store(false)
	l.hook.Store(nil)
	l.delay.Store(0)
}

// after runs do once, when the client has written count more times.
func (l *tcpRelay) after(count int64, do func()) {
	target := l.writes.Load() + count
	var once sync.Once
	hook := func(seen int64) {
		if seen >= target {
			once.Do(do)
		}
	}
	l.hook.Store(&hook)
}
