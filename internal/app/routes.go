package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type keyContext struct {
	userID, keyID, keyName, groupID, workspaceID, subscriptionID string
	dataUsageEnabled                                             bool
	allowedModels                                                []string
}
type contextKey struct{}

func (s *Service) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /readyz", s.readyz)
	mux.Handle("POST /auth/register", s.ipRateLimit(s.register))
	mux.Handle("POST /auth/login", s.ipRateLimit(s.login))
	mux.Handle("POST /auth/email-code", s.ipRateLimit(s.sendEmailCode))
	mux.Handle("POST /auth/password-reset/request", s.ipRateLimit(s.requestPasswordReset))
	mux.Handle("POST /auth/password-reset/confirm", s.ipRateLimit(s.confirmPasswordReset))
	mux.Handle("POST /auth/risk-context", s.optionalAccount(s.createRewardRiskContext))
	mux.Handle("GET /auth/oauth/{provider}", s.ipRateLimit(s.oauthAuthorize))
	mux.HandleFunc("GET /auth/oauth/{provider}/callback", s.ipRateLimit(func(w http.ResponseWriter, r *http.Request) {
		s.optionalAccount(s.oauthCallback).ServeHTTP(w, r)
	}))
	mux.Handle("GET /admin/reward-risk/settings", s.permission("system.manage", s.getRewardRiskSettings))
	mux.Handle("PUT /admin/reward-risk/settings", s.permission("system.manage", s.requireRecentAuth(s.updateRewardRiskSettings)))
	mux.Handle("GET /admin/reward-risk/claims", s.permission("users.read", s.listRewardRiskClaims))
	mux.Handle("GET /admin/reward-risk/events", s.permission("audit.read", s.listRewardRiskEvents))
	mux.Handle("GET /admin/reward-risk/bans", s.permission("users.read", s.listRewardRiskBans))
	mux.Handle("POST /admin/reward-risk/claims/{id}/approve", s.permission("wallets.manage", s.requireRecentAuth(s.approveRewardRiskClaim)))
	mux.Handle("POST /admin/reward-risk/claims/{id}/reject", s.permission("wallets.manage", s.requireRecentAuth(s.rejectRewardRiskClaim)))
	mux.Handle("POST /admin/reward-risk/users/{id}/unban", s.permission("users.manage", s.requireRecentAuth(s.unbanRewardUser)))
	mux.Handle("GET /model-catalog", s.optionalAccount(s.modelCatalog))
	mux.Handle("GET /model-performance", s.ipRateLimitBy(s.performanceLimiter, s.optionalAccount(s.modelPerformance).ServeHTTP))
	mux.HandleFunc("GET /site-settings", s.siteSettings)
	mux.HandleFunc("GET /notifications", s.publicNotifications)
	mux.Handle("GET /rankings", s.ipRateLimitBy(s.rankingsLimiter, s.rankings))
	mux.Handle("GET /public/activity", s.account(s.publicActivity))
	mux.Handle("POST /auth/logout", s.account(s.logout))
	mux.Handle("POST /auth/reauthenticate", s.account(s.reauthenticate))
	mux.Handle("GET /account/legal-consent", s.account(s.getLegalConsent))
	mux.Handle("PUT /account/legal-consent", s.account(s.putLegalConsent))
	mux.Handle("GET /account/data-transfer-consent", s.account(s.getDataTransferConsent))
	mux.Handle("PUT /account/data-transfer-consent", s.account(s.putDataTransferConsent))
	mux.Handle("GET /account/me", s.account(s.accountMe))
	mux.Handle("PUT /account/profile", s.account(s.updateAccountProfile))
	mux.Handle("PUT /account/password", s.account(s.changeAccountPassword))
	mux.Handle("PUT /account/preferences", s.account(s.updateAccountPreferences))
	mux.Handle("GET /account/workspaces", s.account(s.listWorkspaces))
	mux.Handle("POST /account/workspaces", s.account(s.createWorkspace))
	mux.Handle("PUT /account/workspaces/{id}", s.account(s.updateWorkspace))
	mux.Handle("DELETE /account/workspaces/{id}", s.account(s.deleteWorkspace))
	mux.Handle("POST /account/workspaces/{id}/select", s.account(s.selectWorkspace))
	mux.Handle("GET /account/workspaces/{id}/members", s.account(s.listWorkspaceMembers))
	mux.Handle("POST /account/workspaces/{id}/members", s.account(s.addWorkspaceMember))
	mux.Handle("PUT /account/workspaces/{id}/members/{user_id}", s.account(s.updateWorkspaceMember))
	mux.Handle("DELETE /account/workspaces/{id}/members/{user_id}", s.account(s.removeWorkspaceMember))
	mux.Handle("GET /account/keys", s.workspaceAccount(s.accountKeys))
	mux.Handle("POST /account/keys", s.workspaceAccount(s.createAccountKey))
	mux.Handle("PUT /account/keys/{id}", s.workspaceAccount(s.updateAccountKey))
	mux.Handle("PUT /account/keys/{id}/group", s.workspaceAccount(s.setAccountKeyGroup))
	mux.Handle("PUT /account/keys/{id}/models", s.workspaceAccount(s.setAccountKeyModels))
	mux.Handle("POST /account/keys/{id}/revoke", s.workspaceAccount(s.revokeAccountKey))
	mux.Handle("GET /account/keys/{id}/secret", s.workspaceAccount(s.requireRecentAuth(s.revealAccountKey)))
	mux.Handle("GET /account/keys/{id}/quota", s.workspaceAccount(s.keyQuotaList))
	mux.Handle("POST /account/keys/{id}/quota", s.workspaceAccount(s.keyQuotaUpsert))
	mux.Handle("DELETE /account/keys/{id}/quota", s.workspaceAccount(s.keyQuotaDelete))
	mux.Handle("GET /account/usage/active", s.workspaceAccount(s.accountActiveUsage))
	mux.Handle("GET /account/usage", s.workspaceAccount(s.accountUsage))
	mux.Handle("GET /account/usage/daily", s.workspaceAccount(s.accountUsageDaily))
	mux.Handle("GET /account/usage/summary", s.workspaceAccount(s.accountUsageSummary))
	mux.Handle("GET /account/ledger", s.account(s.accountLedger))
	mux.Handle("GET /account/checkin", s.account(s.accountCheckinStatus))
	mux.Handle("POST /account/checkin", s.account(s.accountCheckin))
	mux.Handle("GET /account/payments", s.account(s.listAccountPayments))
	mux.Handle("POST /account/payments", s.account(s.createAccountPayment))
	mux.Handle("GET /account/payments/{order_no}", s.account(s.getAccountPayment))
	mux.Handle("GET /account/orders", s.account(s.accountOrders))
	mux.Handle("POST /account/redeem", s.account(s.redeemCode))
	mux.Handle("GET /account/redemptions", s.account(s.accountRedemptions))
	mux.Handle("POST /account/subscriptions/{id}/reset", s.account(s.useResetCard))
	mux.Handle("GET /account/reset-cards", s.account(s.accountResetCards))
	mux.Handle("GET /account/invitations", s.account(s.accountInvitations))
	mux.Handle("GET /account/groups", s.account(s.accountGroups))
	mux.Handle("GET /account/oauth/connections", s.account(s.listOAuthConnections))
	mux.Handle("POST /account/oauth/{provider}/unlink", s.account(s.unlinkOAuthConnection))
	mux.HandleFunc("GET /payments/epay/notify", s.epayNotify)
	mux.HandleFunc("POST /payments/epay/notify", s.epayNotify)
	mux.Handle("GET /activity-logs", s.account(s.listActivityLogs))
	mux.Handle("GET /subscription-plans", s.optionalAccount(s.publicSubscriptionPlans))
	mux.Handle("GET /account/subscriptions", s.account(s.accountSubscriptions))
	mux.Handle("POST /account/subscriptions", s.account(s.createSubscription))
	mux.Handle("POST /account/subscriptions/balance", s.account(s.createBalanceSubscription))
	mux.Handle("GET /account/subscription-upgrade", s.account(s.accountSubscriptionUpgrade))
	mux.Handle("POST /account/subscriptions/{id}/cancel", s.account(s.cancelSubscription))
	mux.Handle("GET /account/subscription-orders", s.account(s.accountSubscriptionOrders))
	mux.Handle("GET /account/subscription-orders/{order_no}", s.account(s.accountSubscriptionOrder))
	mux.Handle("GET /account/invoice/settings", s.account(s.accountInvoiceSettings))
	mux.Handle("GET /account/invoices/eligible-orders", s.account(s.accountInvoiceEligibleOrders))
	mux.Handle("POST /account/invoices/validate", s.account(s.accountInvoiceValidate))
	mux.Handle("POST /account/invoices/tax-status", s.account(s.accountInvoiceTaxStatus))
	mux.Handle("POST /account/invoices", s.account(s.accountInvoiceSubmit))
	mux.Handle("GET /account/invoices", s.account(s.accountInvoices))
	mux.Handle("GET /account/invoices/{id}/pdf", s.account(s.accountInvoicePDF))
	mux.Handle("POST /account/invoices/{id}/cancel", s.account(s.accountInvoiceCancel))
	mux.Handle("GET /admin/subscription-products", s.permission("system.manage", s.listSubscriptionProducts))
	mux.Handle("POST /admin/subscription-products", s.permission("system.manage", s.createSubscriptionProduct))
	mux.Handle("PUT /admin/subscription-products/{id}", s.permission("system.manage", s.updateSubscriptionProduct))
	mux.Handle("DELETE /admin/subscription-products/{id}", s.permission("system.manage", s.deleteSubscriptionProduct))
	mux.Handle("GET /admin/subscriptions", s.permission("users.read", s.adminListSubscriptions))
	mux.Handle("POST /admin/subscriptions/extend", s.permission("system.manage", s.batchExtendSubscriptions))
	mux.Handle("POST /admin/subscriptions/reset-quotas", s.permission("system.manage", s.resetActiveSubscriptionQuotas))
	mux.Handle("GET /admin/users/{id}/subscriptions", s.permission("users.read", s.adminUserSubscriptions))
	mux.Handle("POST /admin/users/{id}/subscriptions", s.permission("system.manage", s.adminCreateSubscription))
	mux.Handle("PUT /admin/subscriptions/{id}", s.permission("system.manage", s.adminUpdateSubscription))
	mux.Handle("POST /admin/subscriptions/{id}/reset-quotas", s.permission("system.manage", s.adminResetSubscriptionQuota))
	mux.Handle("POST /admin/subscriptions/{id}/void", s.permission("system.manage", s.adminVoidSubscription))
	mux.Handle("DELETE /admin/subscriptions/{id}", s.permission("system.manage", s.adminDeleteSubscription))
	mux.Handle("GET /admin/users", s.permission("users.read", s.listUsers))
	mux.Handle("POST /admin/users/batch-update", s.permission("users.manage", s.requireRecentAuth(s.batchUpdateUsers)))
	mux.Handle("GET /admin/checkins", s.permission("users.read", s.listAdminCheckins))
	mux.Handle("POST /admin/users/{user_id}/checkins/{date}/withdraw", s.permission("wallets.manage", s.requireRecentAuth(s.withdrawAdminCheckin)))
	mux.Handle("POST /admin/users", s.permission("users.manage", s.requireRecentAuth(s.createUser)))
	mux.Handle("PUT /admin/users/{id}", s.permission("users.manage", s.requireRecentAuth(s.updateUser)))
	mux.Handle("POST /admin/users/{id}/role", s.permission("users.authorize", s.requireRecentAuth(s.setUserRole)))
	mux.Handle("PUT /admin/users/{id}/permissions", s.permission("users.authorize", s.requireRecentAuth(s.setUserPermissions)))
	mux.Handle("GET /admin/groups", s.permission("users.read", s.listGroups))
	mux.Handle("GET /group", s.permission("users.read", s.listGroupNames))
	mux.Handle("POST /admin/groups", s.permission("system.manage", s.createGroup))
	mux.Handle("POST /admin/groups/import", s.permission("system.manage", s.importGroups))
	mux.Handle("POST /admin/groups/batch-update", s.permission("system.manage", s.batchUpdateGroups))
	mux.Handle("PUT /admin/groups/{id}", s.permission("system.manage", s.updateGroup))
	mux.Handle("DELETE /admin/groups/{id}", s.permission("system.manage", s.deleteGroup))
	mux.Handle("PUT /admin/users/{id}/groups", s.permission("system.manage", s.setUserGroups))
	mux.Handle("POST /admin/keys", s.permission("keys.manage", s.createKey))
	mux.Handle("GET /admin/keys", s.permission("keys.manage", s.listKeys))
	mux.Handle("POST /admin/keys/{id}/revoke", s.permission("keys.manage", s.revokeKey))
	mux.Handle("PUT /admin/keys/{id}/group", s.permission("keys.manage", s.setKeyGroup))
	mux.Handle("PUT /admin/keys/{id}/models", s.permission("keys.manage", s.setKeyModels))
	mux.Handle("GET /admin/keys/{id}/secret", s.permission("keys.manage", s.requireRecentAuth(s.revealKey)))
	mux.Handle("POST /admin/channels", s.permission("channels.manage", s.createChannel))
	mux.Handle("POST /admin/channels/credentials/migrate", s.permission("channels.manage", s.requireRecentAuth(s.migrateChannelCredentials)))
	mux.Handle("POST /admin/channels/{id}/copy", s.permission("channels.manage", s.copyChannel))
	mux.Handle("PUT /admin/channels/{id}", s.permission("channels.manage", s.requireRecentAuth(s.updateChannel)))
	mux.Handle("POST /admin/channels/models", s.permission("channels.manage", s.fetchChannelModels))
	mux.Handle("GET /admin/channels", s.permission("channels.read", s.listChannels))
	mux.Handle("GET /admin/providers", s.permission("system.manage", s.listProviders))
	mux.Handle("POST /admin/providers", s.permission("system.manage", s.saveProvider))
	mux.Handle("DELETE /admin/providers/{id}", s.permission("system.manage", s.deleteProvider))
	mux.Handle("POST /admin/channels/batch-status", s.permission("channels.manage", s.batchSetChannelStatus))
	mux.Handle("POST /admin/channels/{id}/status", s.permission("channels.manage", s.setChannelStatus))
	mux.Handle("POST /admin/channels/{id}/test", s.permission("channels.manage", s.testChannelHandler))
	mux.Handle("PUT /admin/channels/{id}/groups", s.permission("channels.manage", s.setChannelGroups))
	mux.Handle("GET /admin/request-logs", s.permission("logs.read", s.listLogs))
	mux.Handle("GET /admin/usage-logs", s.permission("logs.read", s.listUsageLogs))
	mux.Handle("GET /admin/usage-active", s.permission("logs.read", s.adminActiveUsage))
	mux.Handle("GET /admin/usage-stats", s.permission("logs.read", s.usageStats))
	mux.Handle("GET /admin/concurrency", s.permission("logs.read", s.concurrencyStatus))
	mux.Handle("GET /admin/pricing", s.permission("pricing.read", s.listPricing))
	mux.Handle("POST /admin/pricing", s.permission("pricing.manage", s.upsertPricing))
	mux.Handle("GET /admin/exchange-rates", s.permission("pricing.read", s.listExchangeRates))
	mux.Handle("POST /admin/exchange-rates", s.permission("pricing.manage", s.upsertExchangeRate))
	mux.Handle("GET /admin/pricing/tiers", s.permission("pricing.read", s.listPricingTiers))
	mux.Handle("POST /admin/pricing/tiers", s.permission("pricing.manage", s.savePricingTier))
	mux.Handle("DELETE /admin/pricing/tiers/{id}", s.permission("pricing.manage", s.deletePricingTier))
	mux.Handle("GET /admin/pricing/time-rules", s.permission("pricing.read", s.listPricingTimeRules))
	mux.Handle("POST /admin/pricing/time-rules", s.permission("pricing.manage", s.savePricingTimeRule))
	mux.Handle("DELETE /admin/pricing/time-rules/{id}", s.permission("pricing.manage", s.deletePricingTimeRule))
	mux.Handle("GET /admin/site-settings", s.permission("system.manage", s.adminSiteSettings))
	mux.Handle("PUT /admin/site-settings", s.permission("system.manage", s.updateSiteSettings))
	mux.Handle("GET /admin/notifications", s.permission("system.manage", s.adminListNotifications))
	mux.Handle("POST /admin/notifications", s.permission("system.manage", s.createNotification))
	mux.Handle("PUT /admin/notifications/{id}", s.permission("system.manage", s.updateNotification))
	mux.Handle("DELETE /admin/notifications/{id}", s.permission("system.manage", s.deleteNotification))
	mux.Handle("GET /admin/reliability-settings", s.permission("system.manage", s.getReliabilitySettings))
	mux.Handle("PUT /admin/reliability-settings", s.permission("system.manage", s.updateReliabilitySettings))
	mux.Handle("GET /admin/conversation-cache/settings", s.permission("system.manage", s.getConversationCacheSettings))
	mux.Handle("PUT /admin/conversation-cache/settings", s.permission("system.manage", s.updateConversationCacheSettings))
	mux.Handle("GET /admin/conversation-cache", s.permission("logs.read", s.listConversationCache))
	mux.Handle("GET /admin/conversation-cache/{id}", s.permission("logs.read", s.getConversationCacheDetail))
	mux.Handle("GET /admin/session-affinity", s.permission("logs.read", s.listSessionAffinity))
	mux.Handle("DELETE /admin/session-affinity", s.permission("system.manage", s.clearSessionAffinity))
	mux.Handle("DELETE /admin/session-affinity/{session}", s.permission("system.manage", s.deleteSessionAffinity))
	mux.Handle("GET /admin/request-audits", s.permission("logs.read", s.listRequestContentAudits))
	mux.Handle("GET /admin/content-policy/settings", s.permission("system.manage", s.getContentPolicySettings))
	mux.Handle("PUT /admin/content-policy/settings", s.permission("system.manage", s.updateContentPolicySettings))
	mux.Handle("GET /admin/content-policy/rules", s.permission("system.manage", s.listContentPolicyRules))
	mux.Handle("POST /admin/content-policy/rules", s.permission("system.manage", s.createContentPolicyRule))
	mux.Handle("POST /admin/content-policy/rules/batch", s.permission("system.manage", s.batchCreateContentPolicyRules))
	mux.Handle("PUT /admin/content-policy/rules/{id}", s.permission("system.manage", s.updateContentPolicyRule))
	mux.Handle("DELETE /admin/content-policy/rules/{id}", s.permission("system.manage", s.deleteContentPolicyRule))
	mux.Handle("GET /admin/orders", s.permission("users.read", s.listAdminOrders))
	mux.Handle("GET /admin/wallet-ledger", s.permission("users.read", s.listAdminWalletLedger))
	mux.Handle("GET /admin/payment-settings", s.permission("system.manage", s.getPaymentSettings))
	mux.Handle("PUT /admin/payment-settings", s.permission("system.manage", s.updatePaymentSettings))
	mux.Handle("GET /admin/invoice-settings", s.permission("system.manage", s.adminGetInvoiceSettings))
	mux.Handle("PUT /admin/invoice-settings", s.permission("system.manage", s.adminUpdateInvoiceSettings))
	mux.Handle("POST /admin/payment-methods", s.permission("system.manage", s.createPaymentMethod))
	mux.Handle("PUT /admin/payment-methods/{id}", s.permission("system.manage", s.updatePaymentMethod))
	mux.Handle("DELETE /admin/payment-methods/{id}", s.permission("system.manage", s.deletePaymentMethod))
	mux.Handle("POST /admin/pricing/newapi/sync", s.permission("pricing.manage", s.syncNewAPIPricing))
	mux.Handle("GET /admin/audit-logs", s.permission("audit.read", s.listAuditLogs))
	mux.Handle("POST /admin/wallets/adjustments", s.permission("wallets.manage", s.adjustBalance))
	mux.Handle("GET /admin/redemption-codes", s.permission("system.manage", s.listRedemptionCodes))
	mux.Handle("POST /admin/redemption-codes", s.permission("system.manage", s.createRedemptionCodes))
	mux.Handle("PUT /admin/redemption-codes/{id}", s.permission("system.manage", s.updateRedemptionCode))
	mux.Handle("DELETE /admin/redemption-codes/{id}", s.permission("system.manage", s.deleteRedemptionCode))
	mux.Handle("GET /admin/redemption-codes/{id}/redemptions", s.permission("system.manage", s.listCodeRedemptions))
	mux.Handle("GET /admin/reset-cards", s.permission("system.manage", s.listResetCards))
	mux.Handle("POST /admin/reset-cards", s.permission("system.manage", s.createResetCards))
	mux.Handle("POST /admin/reset-cards/by-plan", s.permission("system.manage", s.createResetCardsByPlan))
	mux.Handle("POST /admin/reset-cards/all", s.permission("system.manage", s.createResetCardsAll))
	mux.Handle("PUT /admin/reset-cards/{id}", s.permission("system.manage", s.updateResetCard))
	mux.Handle("DELETE /admin/reset-cards/{id}", s.permission("system.manage", s.deleteResetCard))
	mux.Handle("POST /admin/users/{id}/reset-quotas", s.permission("system.manage", s.adminResetUserQuota))
	mux.Handle("GET /admin/model-metadata", s.permission("system.manage", s.listModelMetadata))
	mux.Handle("POST /admin/model-metadata", s.permission("system.manage", s.createModelMetadata))
	mux.Handle("PUT /admin/model-metadata/{id}", s.permission("system.manage", s.updateModelMetadata))
	mux.Handle("DELETE /admin/model-metadata/{id}", s.permission("system.manage", s.deleteModelMetadata))
	mux.Handle("GET /admin/model-routes", s.permission("routes.manage", s.listModelRoutes))
	mux.Handle("POST /admin/model-routes", s.permission("routes.manage", s.createModelRoute))
	mux.Handle("PUT /admin/model-routes/{id}", s.permission("routes.manage", s.updateModelRoute))
	mux.Handle("GET /admin/channels/{id}/keys", s.permission("channels.read", s.listChannelKeys))
	mux.Handle("POST /admin/channels/{id}/keys", s.permission("channels.manage", s.createChannelKey))
	mux.Handle("DELETE /admin/channels/{id}/keys/{keyId}", s.permission("channels.manage", s.deleteChannelKey))
	mux.Handle("PUT /admin/channels/{id}/keys/{keyId}", s.permission("channels.manage", s.updateChannelKey))
	mux.Handle("GET /admin/channels/{id}/keys/{keyId}/secret", s.permission("channels.manage", s.requireRecentAuth(s.revealChannelKey)))
	mux.Handle("POST /admin/channels/{id}/keys/{keyId}/test", s.permission("channels.manage", s.testChannelKey))
	mux.Handle("POST /admin/channels/{id}/keys/{keyId}/status", s.permission("channels.manage", s.setChannelKeyStatus))
	mux.Handle("POST /admin/channels/{id}/keys/migrate", s.permission("channels.manage", s.migrateChannelKeys))
	mux.Handle("GET /admin/channels/{id}/routes", s.permission("routes.manage", s.listChannelRoutes))
	mux.Handle("POST /admin/channels/{id}/routes", s.permission("routes.manage", s.createChannelRoute))
	mux.Handle("PUT /admin/channels/{id}/routes/{routeId}", s.permission("routes.manage", s.updateChannelRoute))
	mux.Handle("DELETE /admin/channels/{id}/routes/{routeId}", s.permission("routes.manage", s.deleteChannelRoute))
	mux.Handle("GET /admin/channels/{id}/quota", s.permission("channels.read", s.getChannelQuotaHandler))
	mux.Handle("POST /admin/channels/{id}/quota", s.permission("channels.manage", s.upsertChannelQuotaHandler))
	mux.Handle("DELETE /admin/channels/{id}/quota", s.permission("channels.manage", s.deleteChannelQuotaHandler))
	mux.Handle("GET /admin/channels/{id}/usage-stats", s.permission("channels.read", s.channelUsageStatsHandler))
	mux.Handle("POST /admin/channels/{id}/balance", s.permission("channels.read", s.channelBalanceHandler))
	mux.Handle("POST /admin/quota-limits", s.permission("quotas.manage", s.upsertQuota))
	mux.Handle("GET /admin/quota-limits", s.permission("quotas.manage", s.listQuotaLimits))
	mux.Handle("DELETE /admin/quota-limits/{id}", s.permission("quotas.manage", s.deleteQuotaLimit))
	mux.Handle("POST /admin/migrate", s.permission("users.authorize", s.requireRecentAuth(s.runMigration)))
	mux.Handle("GET /admin/clusters", s.permission("system.manage", s.listClusters))
	mux.Handle("GET /admin/instances", s.permission("system.manage", s.listAllInstances))
	mux.Handle("POST /admin/clusters", s.permission("system.manage", s.createCluster))
	mux.Handle("PUT /admin/clusters/{id}", s.permission("system.manage", s.updateCluster))
	mux.Handle("DELETE /admin/clusters/{id}", s.permission("system.manage", s.deleteCluster))
	mux.Handle("PUT /admin/clusters/{id}/manager", s.permission("system.manage", s.assignClusterManager))
	mux.Handle("GET /admin/clusters/{id}/instances", s.permission("system.manage", s.listInstances))
	mux.Handle("POST /admin/clusters/{id}/instances", s.permission("system.manage", s.createInstance))
	mux.Handle("PUT /admin/clusters/{id}/instances/{instanceId}", s.permission("system.manage", s.updateInstance))
	mux.Handle("DELETE /admin/clusters/{id}/instances/{instanceId}", s.permission("system.manage", s.deleteInstance))
	mux.Handle("POST /admin/clusters/{id}/sync", s.permission("system.manage", s.syncCluster))
	mux.Handle("GET /admin/clusters/{id}/syncs", s.permission("system.manage", s.listClusterSyncs))
	mux.Handle("GET /admin/clusters/{id}/syncs/{syncId}", s.permission("system.manage", s.getClusterSync))
	mux.Handle("GET /admin/nodes", s.permission("system.manage", s.listNodes))
	mux.Handle("POST /admin/clusters/{id}/nodes", s.adminMutation(s.createNode))
	mux.Handle("PUT /admin/nodes/{id}", s.adminMutation(s.updateNode))
	mux.Handle("DELETE /admin/nodes/{id}", s.adminMutation(s.deleteNode))
	mux.Handle("POST /admin/nodes/{id}/deploy", s.adminMutation(s.deployNode))
	mux.Handle("GET /admin/migrate", s.permission("system.manage", s.getMigrationStatus))
	mux.Handle("GET /admin/migrate/requests", s.permission("system.manage", s.listMigrationRequests))
	mux.Handle("GET /admin/oauth/providers", s.permission("system.manage", s.listOAuthProviders))
	mux.Handle("POST /admin/oauth/providers/{provider}", s.permission("system.manage", s.upsertOAuthProvider))
	mux.Handle("DELETE /admin/oauth/providers/{provider}", s.permission("system.manage", s.deleteOAuthProvider))
	mux.Handle("GET /me", s.api(s.me))
	mux.Handle("GET /me/keys", s.api(s.myKeys))
	mux.Handle("GET /me/usage", s.api(s.myUsage))
	mux.Handle("GET /me/ledger", s.api(s.myLedger))
	mux.Handle("GET /me/groups", s.api(s.myGroups))
	mux.Handle("GET /v1/models", s.api(s.models))
	mux.Handle("POST /v1/chat/completions", s.api(s.chatCompletions))
	for _, path := range []string{"/v1/completions", "/beta/completions", "/v1/embeddings", "/v1/moderations", "/v1/responses/compact", "/v1/responses/input_tokens"} {
		mux.Handle("POST "+path, s.api(s.nativeInference))
	}
	mux.Handle("POST /v1/images/generations", s.api(s.imageGenerations))
	mux.Handle("POST /v1/images/edits", s.api(s.imageEdits))
	mux.Handle("POST /v1/audio/speech", s.api(s.audioSpeech))
	mux.Handle("POST /v1/audio/transcriptions", s.api(s.audioTranscriptions))
	mux.Handle("POST /v1/audio/translations", s.api(s.audioTranscriptions))
	mux.Handle("POST /v2/video_generation", s.api(s.minimaxVideoGenerations))
	mux.Handle("GET /v2/query/video_generation/{id}", s.api(s.getMiniMaxVideo))
	mux.Handle("DELETE /v2/video_generation/{id}", s.api(s.deleteMiniMaxVideo))
	mux.Handle("GET /admin/channels/{id}/minimax-balance-credentials", s.permission("channels.manage", s.getMiniMaxBalanceCredentials))
	mux.Handle("PUT /admin/channels/{id}/minimax-balance-credentials", s.permission("channels.manage", s.requireRecentAuth(s.updateMiniMaxBalanceCredentials)))
	mux.Handle("DELETE /admin/channels/{id}/minimax-balance-credentials", s.permission("channels.manage", s.requireRecentAuth(s.deleteMiniMaxBalanceCredentials)))
	mux.Handle("POST /v1/videos", s.api(s.videoGenerations))
	mux.Handle("GET /v1/videos/{id}", s.api(s.getVideo))
	mux.Handle("GET /v1/videos/{id}/content", s.api(s.getVideoContent))
	mux.Handle("POST /v1/responses", s.api(s.responsesCompletions))
	mux.Handle("GET /v1/responses", s.api(s.responsesWebSocket))
	mux.Handle("GET /responses", s.api(s.responsesWebSocket))
	mux.Handle("GET /backend-api/codex/responses", s.api(s.responsesWebSocket))
	mux.Handle("POST /v1/messages", s.api(s.anthropicMessages))
	mux.Handle("POST /v1/systemone", s.api(s.jevCompletions))
	return recoverPanic(securityHeaders(s.requestID(s.consoleSecurity(s.maintenance(mux)))))
}
func (s *Service) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := randomID()
		if err != nil {
			writeError(w, 500, "internal_error", "could not create request id")
			return
		}
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		// Gateway requests only consume the client IP and a truncated User-Agent;
		// the browser/OS parsing feeds console audit trails exclusively, so it is
		// deferred to the callers that need the full metadata.
		if isGatewayPath(r.URL.Path) {
			ua := r.UserAgent()
			if len(ua) > 256 {
				ua = ua[:256]
			}
			ctx = context.WithValue(ctx, clientInfoKey{}, clientInfo{ip: clientIP(r), userAgent: ua, path: r.URL.Path})
		} else {
			meta := requestMetadata(r)
			ua := meta.userAgent
			if len(ua) > 256 {
				ua = ua[:256]
			}
			ctx = context.WithValue(ctx, clientInfoKey{}, clientInfo{ip: meta.clientIP, userAgent: ua, path: r.URL.Path})
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// isGatewayPath reports whether the request targets the machine-facing API
// surface, where request metadata beyond IP and User-Agent is never used.
func isGatewayPath(path string) bool {
	return strings.HasPrefix(path, "/v1/") || strings.HasPrefix(path, "/v2/") || strings.HasPrefix(path, "/backend-api/") || path == "/me" || strings.HasPrefix(path, "/me/")
}

type requestIDKey struct{}

type clientInfoKey struct{}

type clientInfo struct {
	ip        string
	userAgent string
	path      string
}

func clientInfoFromContext(ctx context.Context) clientInfo {
	info, _ := ctx.Value(clientInfoKey{}).(clientInfo)
	return info
}

func requestID(ctx context.Context) string { id, _ := ctx.Value(requestIDKey{}).(string); return id }
func (s *Service) api(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearer(r)
		if token == "" {
			writeError(w, 401, "invalid_api_key", "API key required")
			return
		}
		k, err := s.loadAPIKeyContext(r.Context(), token)
		if err != nil {
			writeError(w, 401, "invalid_api_key", "invalid or expired API key")
			return
		}
		limitKey := k.keyID
		if isWebSocketUpgrade(r) {
			limitKey = "ws-handshake:" + k.keyID
		}
		allowed, limitErr := allowRateLimit(s.limiter, limitKey, 0)
		if limitErr != nil {
			writeError(w, 503, "rate_limit_unavailable", "could not enforce rate limits")
			return
		}
		if !allowed {
			writeError(w, 429, "rate_limit_exceeded", "too many requests")
			return
		}
		s.touchAPIKey(k.keyID)
		next(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, k)))
	})
}

func (s *Service) loadAPIKeyContext(ctx context.Context, token string) (keyContext, error) {
	var key keyContext
	if token == "" {
		return key, errInvalid
	}
	hashed := hashSecret(token)
	loaded, err := s.apiKeyCache.get(ctx, hashed, func(ctx context.Context) (keyContext, error) {
		var key keyContext
		err := s.db.QueryRow(ctx, `select k.user_id,k.id,k.name,coalesce(k.group_id::text,''),u.data_usage_enabled,k.workspace_id::text,coalesce(k.subscription_id::text,''),coalesce(k.allowed_models,'{}') from api_keys k join users u on u.id=k.user_id join workspaces ws on ws.id=k.workspace_id and ws.archived_at is null join workspace_members wm on wm.workspace_id=k.workspace_id and wm.user_id=k.user_id where k.secret_hash=$1 and k.revoked_at is null and (k.expires_at is null or k.expires_at>now()) and u.enabled and (k.group_id is null or exists(select 1 from groups g where g.id=k.group_id and g."public") or exists(select 1 from user_groups ug where ug.user_id=k.user_id and ug.group_id=k.group_id))`, hashed).Scan(&key.userID, &key.keyID, &key.keyName, &key.groupID, &key.dataUsageEnabled, &key.workspaceID, &key.subscriptionID, &key.allowedModels)
		return key, err
	})
	if err != nil {
		return keyContext{}, err
	}
	return loaded, nil
}

// invalidateAPIKeyContext drops every cached API-key lookup. It is called after
// any api_keys, user, workspace, or group-membership write that can change the
// answer of the key lookup. The TTL alone would also expire the entry, so the
// clear only bounds how long a stale answer can survive a missed write path.
func (s *Service) invalidateAPIKeyContext() {
	s.apiKeyCache.clear()
}

// touchAPIKey refreshes api_keys.last_used_at at most once per keyTouchInterval per key,
// in the background. Writing it on every request turned a single row into a contended
// write hotspot for busy keys; the stamp may now trail real usage by that interval.
func (s *Service) touchAPIKey(keyID string) {
	if !s.keyTouchCache.storeOnce(keyID, struct{}{}) {
		return
	}
	s.background.submit(func(ctx context.Context) {
		_, _ = s.db.Exec(ctx, `update api_keys set last_used_at=now() where id=$1`, keyID)
	})
}

func (s *Service) me(w http.ResponseWriter, r *http.Request) {
	key := r.Context().Value(contextKey{}).(keyContext)
	var email, name, role string
	var balance, reserved any
	err := s.db.QueryRow(r.Context(), `select u.email,u.name,u.role,coalesce(w.balance,0),coalesce(w.reserved,0) from users u left join user_wallets w on w.user_id=u.id where u.id=$1`, key.userID).Scan(&email, &name, &role, &balance, &reserved)
	if err != nil {
		writeError(w, 500, "internal_error", "could not load account")
		return
	}
	writeJSON(w, 200, map[string]any{"user_id": key.userID, "key_id": key.keyID, "workspace_id": key.workspaceID, "email": email, "name": name, "role": role, "balance": balance, "reserved": reserved})
}
func (s *Service) myKeys(w http.ResponseWriter, r *http.Request) {
	key := r.Context().Value(contextKey{}).(keyContext)
	rows, err := s.db.Query(r.Context(), `select k.id,k.name,k.key_prefix,k.expires_at,k.revoked_at,k.last_used_at,k.created_at,coalesce(k.group_id::text,''),coalesce(g.name,''),k.secret_encrypted<>'',coalesce(k.allowed_models,'{}') from api_keys k left join groups g on g.id=k.group_id where k.user_id=$1 and k.workspace_id=$2 order by k.created_at desc`, key.userID, key.workspaceID)
	if err != nil {
		writeError(w, 500, "internal_error", "query failed")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id, name, prefix, groupID, groupName string
		var revealable bool
		var expires, revoked, used, created any
		var allowedModels []string
		if rows.Scan(&id, &name, &prefix, &expires, &revoked, &used, &created, &groupID, &groupName, &revealable, &allowedModels) == nil {
			data = append(data, map[string]any{"id": id, "name": name, "key_prefix": prefix, "group_id": groupID, "group_name": groupName, "expires_at": expires, "revoked_at": revoked, "last_used_at": used, "created_at": created, "revealable": revealable, "allowed_models": allowedModels})
		}
	}
	writeJSON(w, 200, map[string]any{"data": data})
}
func (s *Service) myUsage(w http.ResponseWriter, r *http.Request) {
	key := r.Context().Value(contextKey{}).(keyContext)
	rows, err := s.db.Query(r.Context(), `select request_id,model,prompt_tokens,cached_prompt_tokens,completion_tokens,cost,status,created_at,usage_facts,billing_snapshot from usage_records where user_id=$1 and workspace_id=$2 order by created_at desc limit 100`, key.userID, key.workspaceID)
	if err != nil {
		writeError(w, 500, "internal_error", "query failed")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var requestID, model, status string
		var prompt, cached, completion int
		var cost, created any
		var facts, snapshot json.RawMessage
		if rows.Scan(&requestID, &model, &prompt, &cached, &completion, &cost, &status, &created, &facts, &snapshot) == nil {
			data = append(data, map[string]any{"request_id": requestID, "model": model, "prompt_tokens": prompt, "cached_prompt_tokens": cached, "completion_tokens": completion, "cost": cost, "status": status, "created_at": created, "usage_facts": facts, "billing_snapshot": snapshot})
		}
	}
	writeJSON(w, 200, map[string]any{"data": data})
}
func (s *Service) myLedger(w http.ResponseWriter, r *http.Request) {
	key := r.Context().Value(contextKey{}).(keyContext)
	data, err := s.walletLedger(r.Context(), key.userID)
	if err != nil {
		writeError(w, 500, "internal_error", "query failed")
		return
	}
	writeJSON(w, 200, map[string]any{"data": data})
}
func bearer(r *http.Request) string {
	const p = "Bearer "
	v := r.Header.Get("Authorization")
	if strings.HasPrefix(v, p) {
		return strings.TrimSpace(strings.TrimPrefix(v, p))
	}
	return strings.TrimSpace(r.Header.Get("X-API-Key"))
}
func userIDNumber(value string) any {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return nil
	}
	return id
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	data, err := json.Marshal(v)
	if err != nil {
		_, _ = w.Write([]byte("null\n"))
		return
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.UseNumber()
	var payload any
	if decoder.Decode(&payload) != nil {
		_, _ = w.Write(append(data, '\n'))
		return
	}
	writeNumericUserIDs(payload)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeNumericUserIDs(value any) {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			if key == "user_id" || key == "inviter_id" || key == "origin_user_id" || key == "released_by" || key == "owner_id" || key == "manager_id" || key == "redeemed_by" || key == "used_by" || key == "reviewed_by" || key == "created_by" || key == "updated_by" {
				if text, ok := item.(string); ok {
					if text == "" {
						v[key] = nil
					} else if id, err := strconv.ParseInt(text, 10, 64); err == nil {
						v[key] = json.Number(strconv.FormatInt(id, 10))
					} else {
						v[key] = nil
					}
				}
			} else if key == "user_ids" {
				if ids, ok := item.([]any); ok {
					for i, id := range ids {
						if text, ok := id.(string); ok {
							if parsed, err := strconv.ParseInt(text, 10, 64); err == nil {
								ids[i] = json.Number(strconv.FormatInt(parsed, 10))
							}
						}
					}
				}
			} else {
				writeNumericUserIDs(item)
			}
		}
	case []any:
		for _, item := range v {
			writeNumericUserIDs(item)
		}
	}
}
func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"message": msg, "type": code, "code": code, "request_id": w.Header().Get("X-Request-ID")}})
}
func decode(r *http.Request, target any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, defaultConsoleBodyMaxBytes+1))
	if err != nil {
		return err
	}
	if len(body) > defaultConsoleBodyMaxBytes {
		return errRequestBodyTooLarge
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.DisallowUnknownFields()
	return d.Decode(target)
}

var (
	errInvalid            = errors.New("invalid request")
	errPricingUnavailable = errors.New("pricing unavailable")
	// errChannelCredentials means enabled channels matched the model but none had a
	// usable API key (decryption failure or no key), so the failure is not "no channel".
	errChannelCredentials = errors.New("channel credentials unavailable")
)

func parseExpiry(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, value)
	return &t, err
}
