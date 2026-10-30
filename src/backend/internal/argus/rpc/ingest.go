package rpc

import (
	"context"
	"log/slog"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/ingest"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1/argusv1connect"
)

// IngestHandler serves argus.v1.IngestService.
type IngestHandler struct {
	store  *ingest.Store
	logger *slog.Logger
}

var _ argusv1connect.IngestServiceHandler = (*IngestHandler)(nil)

// NewIngestHandler returns a handler writing through store.
func NewIngestHandler(store *ingest.Store, logger *slog.Logger) *IngestHandler {
	return &IngestHandler{store: store, logger: logger}
}

// IngestContracts stores contract snapshots.
func (h *IngestHandler) IngestContracts(
	ctx context.Context,
	request *connect.Request[argusv1.IngestContractsRequest],
) (*connect.Response[argusv1.IngestContractsResponse], error) {
	snapshots := request.Msg.GetSnapshots()
	if err := h.store.Contracts(ctx, snapshots); err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	return connect.NewResponse(&argusv1.IngestContractsResponse{Accepted: uint32(len(snapshots))}), nil
}

// IngestTenderParticipants stores tender participant lists.
func (h *IngestHandler) IngestTenderParticipants(
	ctx context.Context,
	request *connect.Request[argusv1.IngestTenderParticipantsRequest],
) (*connect.Response[argusv1.IngestTenderParticipantsResponse], error) {
	snapshots := request.Msg.GetSnapshots()
	if err := h.store.TenderParticipants(ctx, snapshots); err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	return connect.NewResponse(&argusv1.IngestTenderParticipantsResponse{Accepted: uint32(len(snapshots))}), nil
}

// IngestReferencePrices stores reference prices.
func (h *IngestHandler) IngestReferencePrices(
	ctx context.Context,
	request *connect.Request[argusv1.IngestReferencePricesRequest],
) (*connect.Response[argusv1.IngestReferencePricesResponse], error) {
	prices := request.Msg.GetPrices()
	if err := h.store.ReferencePrices(ctx, prices); err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	return connect.NewResponse(&argusv1.IngestReferencePricesResponse{Accepted: uint32(len(prices))}), nil
}

// IngestRNUEntries stores a page of the register of unreliable suppliers.
func (h *IngestHandler) IngestRNUEntries(
	ctx context.Context,
	request *connect.Request[argusv1.IngestRNUEntriesRequest],
) (*connect.Response[argusv1.IngestRNUEntriesResponse], error) {
	entries := request.Msg.GetEntries()
	if err := h.store.RNUEntries(ctx, request.Msg.GetGeneration(), entries); err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	return connect.NewResponse(&argusv1.IngestRNUEntriesResponse{Accepted: uint32(len(entries))}), nil
}

// IngestActiveTenders stores a page of the open tenders.
func (h *IngestHandler) IngestActiveTenders(
	ctx context.Context,
	request *connect.Request[argusv1.IngestActiveTendersRequest],
) (*connect.Response[argusv1.IngestActiveTendersResponse], error) {
	tenders := request.Msg.GetTenders()
	if err := h.store.ActiveTenders(ctx, request.Msg.GetGeneration(), request.Msg.GetWindowStart(), tenders); err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	return connect.NewResponse(&argusv1.IngestActiveTendersResponse{Accepted: uint32(len(tenders))}), nil
}
