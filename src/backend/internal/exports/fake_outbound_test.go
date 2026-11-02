package exports

import (
	"context"
	"fmt"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

// fakeObjectStore keeps objects in memory and lists what was uploaded and
// deleted. Like S3, deleting a missing key succeeds and publishing copies.
type fakeObjectStore struct {
	mu        sync.Mutex
	bucket    string
	objects   map[string]string
	uploaded  []string
	deleted   []string
	presigned []fakePresignedURL

	failPublish error
	failDelete  error
	failExists  error
	failPresign error
	// onUpload runs when an upload starts, before its body is read.
	onUpload func()
}

type fakePresignedURL struct {
	bucket, key string
	expires     time.Duration
}

func newFakeObjectStore() *fakeObjectStore {
	return &fakeObjectStore{bucket: "bucket", objects: map[string]string{}}
}

func objectPath(bucket, key string) string { return bucket + "/" + key }

// put stores an object an earlier run left behind.
func (s *fakeObjectStore) put(bucket, key, content string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[objectPath(bucket, key)] = content
}

func (s *fakeObjectStore) object(bucket, key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	content, found := s.objects[objectPath(bucket, key)]
	return content, found
}

func (s *fakeObjectStore) uploadedKeys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.uploaded)
}

func (s *fakeObjectStore) deletedKeys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.deleted)
}

func (s *fakeObjectStore) GetBucket() string { return s.bucket }

func (s *fakeObjectStore) UploadObject(_ context.Context, bucket, key string, body io.Reader, _ string) (string, error) {
	if s.onUpload != nil {
		s.onUpload()
	}
	content, err := io.ReadAll(body)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[objectPath(bucket, key)] = string(content)
	s.uploaded = append(s.uploaded, key)
	return key, nil
}

func (s *fakeObjectStore) PublishObject(_ context.Context, bucket, stagingKey, finalKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failPublish != nil {
		return s.failPublish
	}
	content, found := s.objects[objectPath(bucket, stagingKey)]
	if !found {
		return fmt.Errorf("copy staging object: %s is missing", stagingKey)
	}
	s.objects[objectPath(bucket, finalKey)] = content
	return nil
}

func (s *fakeObjectStore) FileExists(_ context.Context, bucket, key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failExists != nil {
		return false, s.failExists
	}
	_, found := s.objects[objectPath(bucket, key)]
	return found, nil
}

func (s *fakeObjectStore) DeleteObject(_ context.Context, bucket, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failDelete != nil {
		return s.failDelete
	}
	delete(s.objects, objectPath(bucket, key))
	s.deleted = append(s.deleted, key)
	return nil
}

func (s *fakeObjectStore) PresignFileDownload(_ context.Context, bucket, key string, expires time.Duration) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failPresign != nil {
		return "", s.failPresign
	}
	s.presigned = append(s.presigned, fakePresignedURL{bucket: bucket, key: key, expires: expires})
	return "https://s3.example.com/" + objectPath(bucket, key), nil
}

// fakeTelegram records the notifications a use case sent.
type fakeTelegram struct {
	mu            sync.Mutex
	created       []export.Unload
	completed     []export.Unload
	userCompleted []export.Unload
	// onCreated decides how sending a creation notification ends.
	onCreated func(context.Context) error
	// onUserCompleted decides how sending the owner's notification ends.
	onUserCompleted func() error
}

func (f *fakeTelegram) NotifyUnloadCreated(ctx context.Context, unload export.Unload) error {
	f.mu.Lock()
	f.created = append(f.created, unload)
	f.mu.Unlock()
	if f.onCreated != nil {
		return f.onCreated(ctx)
	}
	return nil
}

func (f *fakeTelegram) NotifyUnloadCompleted(_ context.Context, unload export.Unload) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.completed = append(f.completed, unload)
	return nil
}

func (f *fakeTelegram) NotifyUserUnloadCompleted(_ context.Context, unload export.Unload) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.onUserCompleted != nil {
		if err := f.onUserCompleted(); err != nil {
			return err
		}
	}
	f.userCompleted = append(f.userCompleted, unload)
	return nil
}

func (f *fakeTelegram) sent() (created, completed, userCompleted []export.Unload) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.created), slices.Clone(f.completed), slices.Clone(f.userCompleted)
}
