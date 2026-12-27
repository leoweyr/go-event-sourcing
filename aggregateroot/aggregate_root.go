package aggregateroot

import (
	"context"
	"errors"

	eventsourcing "go.leoweyr.com/go-event-sourcing/v6"
	"go.leoweyr.com/go-event-sourcing/v6/envelope"
	"go.leoweyr.com/go-event-sourcing/v6/eventstore"
)

// AggregateRoot provides the common event sourcing infrastructure for all aggregate roots.
type AggregateRoot struct {
	minter           *envelope.EventEnvelopeMinter
	aggregateType    string
	aggregateId      string
	aggregateVersion int
	applier          EventApplier
}

// NewAggregateRoot creates an AggregateRoot pre-seeded with the given aggregate type, identifier, and applier.
// When store is non-nil, it fetches and replays all historical events to reconstitute state.
// Returns AggregateNotFoundError if store is non-nil but no events exist for the given aggregate type and identifier.
func NewAggregateRoot(requestContext context.Context, applier EventApplier, aggregateType string, aggregateId string, store eventstore.EventStore) (AggregateRoot, error) {
	var root AggregateRoot = AggregateRoot{
		minter:        envelope.SharedEventEnvelopeMinter(),
		aggregateType: aggregateType,
		aggregateId:   aggregateId,
		applier:       applier,
	}

	if store == nil {
		return root, nil
	}

	var envelopes []envelope.EventEnvelope
	var fetchError error
	envelopes, fetchError = store.GetByAggregateTypeAndAggregateIDOrderByAggregateVersionAsc(requestContext, aggregateType, aggregateId)

	if errors.Is(fetchError, eventstore.ErrEventNotFound) {
		return AggregateRoot{}, AggregateNotFoundError{AggregateType: aggregateType, AggregateId: aggregateId}
	}

	if fetchError != nil {
		return AggregateRoot{}, fetchError
	}

	if len(envelopes) == 0 {
		return AggregateRoot{}, AggregateNotFoundError{AggregateType: aggregateType, AggregateId: aggregateId}
	}

	var reconstitutionError error = root.reconstitute(envelopes)

	if reconstitutionError != nil {
		return AggregateRoot{}, reconstitutionError
	}

	return root, nil
}

// reconstitute replays a sequence of historical event envelopes to rebuild the aggregate state.
func (root *AggregateRoot) reconstitute(envelopes []envelope.EventEnvelope) error {
	var envelope envelope.EventEnvelope

	for _, envelope = range envelopes {
		var applyError error = root.applier.ApplyEvent(envelope)

		if applyError != nil {
			return applyError
		}

		root.aggregateVersion = envelope.AggregateVersion
	}

	return nil
}

// AggregateId returns the aggregate identifier.
func (root *AggregateRoot) AggregateId() string {
	return root.aggregateId
}

// Raise mints an event envelope from a domain fact, applies it via the concrete aggregate, and advances the committed version.
func (root *AggregateRoot) Raise(traceChain *eventsourcing.TraceChain, fact envelope.EventFact) error {
	var nextVersion int = root.aggregateVersion + 1
	var envelope envelope.EventEnvelope
	var mintError error
	envelope, mintError = root.minter.Mint(traceChain.OriginEventId(), root.aggregateId, nextVersion, traceChain.TraceId(), traceChain.LastEventId(), fact)

	if mintError != nil {
		return mintError
	}

	var applyError error = root.applier.ApplyEvent(envelope)

	if applyError != nil {
		return applyError
	}

	traceChain.Append(envelope)
	root.aggregateVersion = envelope.AggregateVersion

	return nil
}
