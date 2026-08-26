package domain

type State string

const (
	StateDraft       State = "draft"
	StateUnderReview State = "under_review"
	StateApproved    State = "approved"
	StateIssued      State = "issued"
	StateRejected    State = "rejected"
	StateRevoked     State = "revoked"
	StateArchived    State = "archived"
)

func (s State) String() string { return string(s) }

func (s State) Terminal() bool {
	switch s {
	case StateIssued, StateRevoked, StateArchived:
		return true
	default:
		return false
	}
}

func (s State) CanTransitionTo(next State) bool {
	switch s {
	case StateDraft:
		return next == StateUnderReview
	case StateUnderReview:
		return next == StateApproved || next == StateRejected
	case StateRejected:
		return next == StateUnderReview
	case StateApproved:
		return next == StateIssued
	case StateIssued:
		return next == StateRevoked || next == StateArchived
	case StateRevoked:
		return next == StateArchived
	case StateArchived:
		return false
	default:
		return false
	}
}

