package repository

import (
	"context"
	"time"

	"github.com/finance_app/backend/internal/domain"
)

type DBTransaction interface {
	Begin(ctx context.Context) (context.Context, error)
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) (*domain.User, error)
	GetByID(ctx context.Context, id int) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByExternalID(ctx context.Context, externalID string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id int) error
	// Search returns users whose name or email matches query (case-insensitive),
	// capped at limit. An empty query returns the first `limit` users. Used by
	// the admin impersonation user picker.
	Search(ctx context.Context, query string, limit int) ([]*domain.User, error)
}

// ImpersonationRepository persists the admin impersonation audit trail.
type ImpersonationRepository interface {
	Create(ctx context.Context, session *domain.ImpersonationSession) error
	GetByID(ctx context.Context, id string) (*domain.ImpersonationSession, error)
	// Revoke marks the session ended at the given time. No-op if already revoked.
	Revoke(ctx context.Context, id string, at time.Time) error
}

// MCPAuthorizationRepository persists OAuth client registrations and
// one-time authorization codes for the MCP resource.
type MCPAuthorizationRepository interface {
	CreateClient(ctx context.Context, client *domain.MCPRegisteredClient) error
	GetClient(ctx context.Context, id string) (*domain.MCPRegisteredClient, error)
	CreateAuthorizationCode(ctx context.Context, code *domain.MCPAuthorizationCode) error
	// ConsumeAuthorizationCode atomically marks a matching, unexpired code as
	// used. It returns nil when the grant is invalid or has already been used.
	ConsumeAuthorizationCode(ctx context.Context, codeHash, clientID, redirectURI, codeChallenge string, now time.Time) (*domain.MCPAuthorizationCode, error)
}

type UserSocialRepository interface {
	Create(ctx context.Context, userSocial *domain.UserSocial) error
	GetByProviderID(ctx context.Context, provider domain.ProviderType, providerID string) (*domain.UserSocial, error)
	GetByUserID(ctx context.Context, userID int) ([]*domain.UserSocial, error)
	Delete(ctx context.Context, userID int, provider domain.ProviderType) error
}

type UserConnectionRepository interface {
	Create(ctx context.Context, userConnection *domain.UserConnection) (*domain.UserConnection, error)
	Update(ctx context.Context, userConnection *domain.UserConnection) error
	Delete(ctx context.Context, id int) error
	Search(ctx context.Context, options domain.UserConnectionSearchOptions) ([]*domain.UserConnection, error)
}

type AccountRepository interface {
	Create(ctx context.Context, account *domain.Account) (*domain.Account, error)
	GetByID(ctx context.Context, id int) (*domain.Account, error)
	GetByUserID(ctx context.Context, userID int) ([]*domain.Account, error)
	GetSharedAccounts(ctx context.Context, userID int) ([]*domain.Account, error)
	Update(ctx context.Context, account *domain.Account) error
	Delete(ctx context.Context, id int) error
	Deactivate(ctx context.Context, id int) error
	Activate(ctx context.Context, id int) error
	// Reorder persists the given account order (by position) for the user.
	// IDs not owned by the user are ignored.
	Reorder(ctx context.Context, userID int, orderedIDs []int) error
	Search(ctx context.Context, options domain.AccountSearchOptions) ([]*domain.Account, error)
}

// InvestmentRepository persists investment assets and the movements that link
// regular transactions to them. Ownership scoping is the service's job: every
// asset row carries user_id, and SearchAssets accepts UserIDs.
type InvestmentRepository interface {
	CreateAsset(ctx context.Context, asset *domain.InvestmentAsset) (*domain.InvestmentAsset, error)
	UpdateAsset(ctx context.Context, asset *domain.InvestmentAsset) error
	DeleteAsset(ctx context.Context, id int) error
	// SearchAssets returns the matching assets with their Summary populated.
	SearchAssets(ctx context.Context, options domain.InvestmentAssetSearchOptions) ([]*domain.InvestmentAsset, error)
	CreateMovement(ctx context.Context, movement *domain.InvestmentMovement) (*domain.InvestmentMovement, error)
	// SearchMovements returns movements whose backing transaction is not
	// soft-deleted, newest first, enriched with the transaction's data.
	SearchMovements(ctx context.Context, options domain.InvestmentMovementSearchOptions) ([]*domain.InvestmentMovement, error)
	DeleteMovement(ctx context.Context, id int) error
	// SetAccountType changes an account's kind (checking ↔ investment). It is
	// kept here rather than in AccountRepository because only the investment
	// conversion changes it, and AccountRepository.Update deliberately never
	// writes it.
	SetAccountType(ctx context.Context, accountID int, accountType domain.AccountType) error
	// SearchLinkableTransfers lists the user's transfers into or out of the
	// account that no asset references yet.
	SearchLinkableTransfers(ctx context.Context, userID, accountID int) ([]*domain.LinkableTransfer, error)
}

type CategoryRepository interface {
	Create(ctx context.Context, category *domain.Category) (*domain.Category, error)
	Search(ctx context.Context, options domain.CategorySearchOptions) ([]*domain.Category, error)
	Update(ctx context.Context, category *domain.Category) error
	Delete(ctx context.Context, id int) error
}

type TagRepository interface {
	Create(ctx context.Context, tag *domain.Tag) (*domain.Tag, error)
	Update(ctx context.Context, tag *domain.Tag) error
	Delete(ctx context.Context, id int) error
	Search(ctx context.Context, options domain.TagSearchOptions) ([]*domain.Tag, error)
}

type TransactionRepository interface { //nolint:interfacebloat // transaction is the domain root; related reads/writes naturally cluster here
	Create(ctx context.Context, transaction *domain.Transaction) (*domain.Transaction, error)
	Update(ctx context.Context, transaction *domain.Transaction) error
	Search(ctx context.Context, filter domain.TransactionFilter) ([]*domain.Transaction, error)
	SearchOne(ctx context.Context, filter domain.TransactionFilter) (*domain.Transaction, error)
	Count(ctx context.Context, filter domain.TransactionFilter) (int64, error)
	FindOrphanedSettlementTransactions(ctx context.Context, filter domain.TransactionFilter) ([]*domain.Transaction, error)
	Delete(ctx context.Context, ids []int) error
	// ReassignAccount moves all non-deleted transactions from one account to another.
	ReassignAccount(ctx context.Context, fromAccountID, toAccountID int) error
	GetGroupedByRecurrences(ctx context.Context, userID *int, recurrenceIDs []int) (map[int][]*domain.Transaction, error)
	GetSourceTransactionIDs(ctx context.Context, linkedTransactionID int) ([]int, error)
	UpdateAmountByIDs(ctx context.Context, ids []int, amount int64) error
	UpdateReviewedByIDs(ctx context.Context, userID int, ids []int, reviewed bool) error
	GetBalance(ctx context.Context, filter domain.BalanceFilter) (*domain.BalanceResult, error)
	NullifyCategory(ctx context.Context, categoryID int) error
	ReassignCategory(ctx context.Context, fromID, toID int) error
}

type TransactionRecurrenceRepository interface {
	Create(ctx context.Context, recurrence *domain.TransactionRecurrence) (*domain.TransactionRecurrence, error)
	Update(ctx context.Context, recurrence *domain.TransactionRecurrence) error
	Delete(ctx context.Context, ids []int) error
	Search(ctx context.Context, filter domain.TransactionRecurrenceFilter) ([]*domain.TransactionRecurrence, error)
}

type UserSettingsRepository interface {
	GetByUserID(ctx context.Context, userID int) (*domain.UserSettings, error)
	CreateOrUpdate(ctx context.Context, settings *domain.UserSettings) error
}

type SettlementRepository interface {
	Search(ctx context.Context, filter domain.SettlementFilter) ([]*domain.Settlement, error)
	Create(ctx context.Context, settlement *domain.Settlement) (*domain.Settlement, error)
	Update(ctx context.Context, settlement *domain.Settlement) error
	Delete(ctx context.Context, ids []int) error
	UpdateReviewedByIDs(ctx context.Context, userID int, ids []int, reviewed bool) error
}

type ChargeRepository interface {
	Create(ctx context.Context, charge *domain.Charge) (*domain.Charge, error)
	GetByID(ctx context.Context, id int) (*domain.Charge, error)
	Search(ctx context.Context, options domain.ChargeSearchOptions) ([]*domain.Charge, error)
	Update(ctx context.Context, charge *domain.Charge) error
	Delete(ctx context.Context, id int) error
	Count(ctx context.Context, options domain.ChargeSearchOptions) (int64, error)
	ConditionalAccept(ctx context.Context, id int) error
	// ReassignAccountRefs repoints charger/payer account references from one
	// account to another (used when an account's data is migrated on delete).
	// On a plain hard delete the FK (ON DELETE SET NULL) clears the refs instead.
	ReassignAccountRefs(ctx context.Context, fromAccountID, toAccountID int) error
}

// PushSubscriptionRepository manages push subscription persistence.
// DeleteByEndpoint is IDOR-scoped (user_id + endpoint); DeleteByEndpointAdmin
// is intentionally unscoped and must only be called by internal server-side
// pruning logic after a 404/410 response from the push service (Phase 23).
type PushSubscriptionRepository interface {
	// Upsert inserts or updates a push subscription keyed on endpoint.
	// DESIGN: endpoint is globally unique (not per-user).  On conflict the row,
	// including user_id, is reassigned to the latest subscriber.  This
	// intentionally supports shared-device re-registration (e.g. partners
	// sharing one browser): when the same browser re-registers its push
	// subscription, the row is transferred to whoever is currently logged in.
	// The push endpoint is an unguessable per-browser secret never exposed by
	// any API, so cross-user takeover requires already possessing that secret.
	// See research pitfall 1 in 22-RESEARCH.md.
	Upsert(ctx context.Context, sub *domain.PushSubscription) error
	DeleteByEndpoint(ctx context.Context, userID int, endpoint string) error
	DeleteByEndpointAdmin(ctx context.Context, endpoint string) error
	ExistsForUser(ctx context.Context, userID int, endpoint string) (bool, error)
	// ListByUserID returns all active subscriptions for a recipient user.
	// Called from the dispatch goroutine; no IDOR guard needed (internal call only).
	ListByUserID(ctx context.Context, userID int) ([]*domain.PushSubscription, error)
}

type NotificationRepository interface {
	Create(ctx context.Context, notification *domain.Notification) (*domain.Notification, error)
	List(ctx context.Context, filter domain.NotificationFilter) (*domain.NotificationListResult, error)
	UnreadCount(ctx context.Context, userID int) (int64, error)
	MarkRead(ctx context.Context, userID, notificationID int) error
	MarkAllRead(ctx context.Context, userID int) error
	Delete(ctx context.Context, userID, notificationID int) error
	DeleteAllRead(ctx context.Context, userID int) error
}

// TransactionTemplateRepository manages per-user transaction templates.
// GetByIDForUser/Update/Delete are scoped by (id, user_id) — SAFE-02:
// a row that doesn't match the caller returns NOT_FOUND (via RowsAffected == 0
// or ErrRecordNotFound), never leaking existence across users.
// This repository is deliberately NOT joined into Search/GetBalance/settlement
// queries (P26 isolation guarantee).
type TransactionTemplateRepository interface {
	ListByUserID(ctx context.Context, userID int) ([]*domain.TransactionTemplate, error)
	Create(ctx context.Context, t *domain.TransactionTemplate) (*domain.TransactionTemplate, error)
	GetByIDForUser(ctx context.Context, userID, id int) (*domain.TransactionTemplate, error)
	Update(ctx context.Context, userID int, t *domain.TransactionTemplate) error
	Delete(ctx context.Context, userID, id int) error
	MarkUsed(ctx context.Context, userID, id int) error
}

// Repositories contains all repository interfaces
type Repositories struct {
	DBTransaction         DBTransaction
	User                  UserRepository
	UserSocial            UserSocialRepository
	Account               AccountRepository
	Category              CategoryRepository
	Tag                   TagRepository
	Transaction           TransactionRepository
	TransactionRecurrence TransactionRecurrenceRepository
	UserSettings          UserSettingsRepository
	UserConnection        UserConnectionRepository
	Settlement            SettlementRepository
	Charge                ChargeRepository
	PushSubscription      PushSubscriptionRepository
	Notification          NotificationRepository
	TransactionTemplate   TransactionTemplateRepository
	Impersonation         ImpersonationRepository
	MCPAuthorization      MCPAuthorizationRepository
	Investment            InvestmentRepository
}
