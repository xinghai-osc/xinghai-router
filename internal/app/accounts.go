package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type accountContext struct {
	userID             string
	role               string
	permissions        map[string]bool
	mustChangePassword bool
	reauthenticatedAt  *time.Time
	sessionHash        string
	workspaceID        string
	workspaceRole      string
}
type accountContextKey struct{}

func (s *Service) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email          string `json:"email"`
		Name           string `json:"name"`
		Password       string `json:"password"`
		Code           string `json:"code"`
		InvitationCode string `json:"invitation_code"`
		RiskContextID  string `json:"risk_context_id"`
		geetestPayload
		corptchaPayload
	}
	if decode(r, &in) != nil || !validAccountInput(in.Email, in.Name, in.Password) {
		writeError(w, http.StatusBadRequest, "invalid_request", "a valid email, name, and password of at least 8 characters are required")
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	allowed, err := s.registrationEmailAllowed(r.Context(), email)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not check registration email")
		return
	}
	if !allowed {
		writeError(w, http.StatusForbidden, "email_not_allowed", "this email is not allowed to register")
		return
	}
	clientIP := requestMetadata(r).clientIP
	if s.limiter != nil {
		if !s.limiter.allowN("auth:register:ip:"+clientIP, authRegisterPerMinute) || !s.limiter.allowN("auth:register:email:"+email, authRegisterPerMinute) {
			writeError(w, http.StatusTooManyRequests, "rate_limit_exceeded", "too many registration attempts")
			return
		}
	}
	sys, configErr := s.checkedSystemConfig(r.Context())
	if configErr != nil {
		writeError(w, http.StatusServiceUnavailable, "security_config_unavailable", "security configuration is unavailable")
		return
	}
	var emailVerifiedAt *time.Time
	if sys.emailVerificationEnabled() {
		if strings.TrimSpace(in.Code) == "" {
			writeError(w, http.StatusBadRequest, "code_required", "the email verification code is required")
			return
		}
		if err := s.verifyEmailCode(r.Context(), in.Email, strings.TrimSpace(in.Code)); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_code", err.Error())
			return
		}
		verifiedAt := time.Now()
		emailVerifiedAt = &verifiedAt
	}
	if err := s.verifyCaptcha(r.Context(), in.geetestPayload, in.corptchaPayload, captchaPurposeRegister); err != nil {
		writeError(w, http.StatusForbidden, "captcha_failed", err.Error())
		return
	}
	passwordHash, err := hashPassword(in.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not secure password")
		return
	}
	signals, err := s.rewardSignals(w, r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not check account risk")
		return
	}
	tx, err := s.beginRewardRiskTx(r.Context(), true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create account")
		return
	}
	defer tx.Rollback(r.Context())
	var id string
	err = tx.QueryRow(r.Context(), `insert into users(email,name,role,password_hash,email_verified_at) values($1,$2,'user',$3,$4) returning id`, email, strings.TrimSpace(in.Name), passwordHash, emailVerifiedAt).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "users_name_key" {
				writeError(w, http.StatusConflict, "conflict", "username already exists")
			} else {
				writeError(w, http.StatusConflict, "conflict", "email already exists")
			}
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create account")
		return
	}
	if _, err = tx.Exec(r.Context(), `insert into user_wallets(user_id) values($1) on conflict do nothing`, id); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create account")
		return
	}
	signals, err = s.consumeRewardContextTx(r.Context(), tx, strings.TrimSpace(in.RiskContextID), "register", signals, id)
	if err != nil {
		if errors.Is(err, errRiskContext) {
			writeError(w, http.StatusBadRequest, "invalid_risk_context", "invalid reward risk context")
		} else {
			writeError(w, http.StatusInternalServerError, "internal_error", "could not check account risk")
		}
		return
	}
	sourceID, err := randomID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create account")
		return
	}
	invitationCode := strings.ToUpper(strings.TrimSpace(in.InvitationCode))
	var inviterID, inviterReward, inviteeReward string
	var rewardInviter, rewardInvitee bool
	if invitationCode != "" {
		var invitationsEnabled bool
		err = tx.QueryRow(r.Context(), `select s.invitations_enabled,c.user_id::text,s.inviter_reward::text,s.invitee_reward::text,s.inviter_reward>0,s.invitee_reward>0 from site_settings s join invitation_codes c on c.code=$1 join users u on u.id=c.user_id and u.enabled where s.id=true`, invitationCode).Scan(&invitationsEnabled, &inviterID, &inviterReward, &inviteeReward, &rewardInviter, &rewardInvitee)
		if err == pgx.ErrNoRows || (err == nil && !invitationsEnabled) {
			writeError(w, http.StatusBadRequest, "invalid_invitation_code", "invalid invitation code")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "could not apply invitation")
			return
		}
		var inviterEnabled bool
		err = tx.QueryRow(r.Context(), `select enabled from users where id=$1 for update`, inviterID).Scan(&inviterEnabled)
		if err == pgx.ErrNoRows || (err == nil && !inviterEnabled) {
			writeError(w, http.StatusBadRequest, "invalid_invitation_code", "invalid invitation code")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "could not apply invitation")
			return
		}
	}
	decision, err := s.evaluateRewardRiskTx(r.Context(), tx, signals, id, "register", sourceID, inviterID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not check account risk")
		return
	}
	if invitationCode != "" {
		if _, err = tx.Exec(r.Context(), `insert into invitations(id,inviter_id,invitee_id,code,inviter_reward,invitee_reward,created_at) values($1,$2,$3,$4,$5,$6,clock_timestamp())`, sourceID, inviterID, id, invitationCode, inviterReward, inviteeReward); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "could not apply invitation")
			return
		}
		if rewardInviter {
			if _, err = s.createRewardClaimTx(r.Context(), tx, decision, inviterID, id, "invitation", sourceID, inviterReward); err != nil {
				writeError(w, http.StatusInternalServerError, "internal_error", "could not apply invitation reward")
				return
			}
		}
		if rewardInvitee {
			if _, err = s.createRewardClaimTx(r.Context(), tx, decision, id, id, "invitation", sourceID, inviteeReward); err != nil {
				writeError(w, http.StatusInternalServerError, "internal_error", "could not apply invitation reward")
				return
			}
		}
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create account")
		return
	}
	if decision.Action == "ban" {
		s.invalidateAPIKeyContext()
		writeError(w, http.StatusForbidden, "account_restricted", "account is restricted")
		return
	}
	s.auditActor(r, id, "account.registered", "user", id, nil)
	s.createSession(w, r, id, http.StatusCreated, passwordHash)
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		geetestPayload
		corptchaPayload
	}
	if decode(r, &in) != nil || strings.TrimSpace(in.Email) == "" || in.Password == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "email or username and password are required")
		return
	}
	if !validPasswordLength(in.Password) {
		writeError(w, http.StatusBadRequest, "invalid_request", "password must be between 8 and 72 characters")
		return
	}
	identifier := strings.TrimSpace(in.Email)
	isEmail := strings.Contains(identifier, "@")
	rateLimitKey := identifier
	if isEmail {
		identifier = strings.ToLower(identifier)
		rateLimitKey = identifier
	}
	clientIP := requestMetadata(r).clientIP
	if s.limiter != nil {
		if !s.limiter.allowN("auth:login:ip:"+clientIP, authLoginPerMinute) || !s.limiter.allowN("auth:login:email:"+rateLimitKey, authLoginPerMinute) {
			writeError(w, http.StatusTooManyRequests, "rate_limit_exceeded", "too many login attempts")
			return
		}
	}
	if err := s.verifyCaptcha(r.Context(), in.geetestPayload, in.corptchaPayload, captchaPurposeLogin); err != nil {
		writeError(w, http.StatusForbidden, "captcha_failed", err.Error())
		return
	}
	var userID, email, passwordHash string
	var query string
	if isEmail {
		query = `select id,email,password_hash from users where email=$1 and enabled and password_hash is not null`
	} else {
		query = `select id,email,password_hash from users where name=$1 and enabled and password_hash is not null`
	}
	err := s.db.QueryRow(r.Context(), query, identifier).Scan(&userID, &email, &passwordHash)
	if err != nil {
		// Spend comparable time to a real bcrypt check so missing users are not free to probe.
		_ = passwordMatches(dummyPasswordHash, in.Password)
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "invalid email or username or password")
		return
	}
	if !passwordMatches(passwordHash, in.Password) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "invalid email or username or password")
		return
	}
	if err = s.recordRewardLogin(w, r, userID); err != nil {
		if errors.Is(err, errRiskAccountRestricted) {
			writeError(w, http.StatusForbidden, "account_restricted", "account is restricted")
		} else {
			writeError(w, http.StatusInternalServerError, "internal_error", "could not record account login")
		}
		return
	}
	s.auditActor(r, userID, "account.logged_in", "user", userID, nil)
	s.notifyLogin(r.Context(), email, requestMetadata(r))
	s.createSession(w, r, userID, http.StatusOK, passwordHash)
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	if _, err := s.db.Exec(r.Context(), `delete from user_sessions where token_hash=$1`, hashSecret(sessionToken(r))); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not revoke session")
		return
	}
	s.clearSessionCookie(w)
	s.auditActor(r, account.userID, "account.logged_out", "user", account.userID, nil)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) accountMe(w http.ResponseWriter, r *http.Request) {
	account := r.Context().Value(accountContextKey{}).(accountContext)
	var email, name, role, avatarURL string
	var leaderboardOptIn, leaderboardMaskName, mustChangePassword, dataUsageEnabled bool
	var balance, reserved, pendingSettlement any
	err := s.db.QueryRow(r.Context(), `select u.email,u.name,u.role,u.avatar_url,u.leaderboard_opt_in,u.leaderboard_mask_name,u.must_change_password,u.data_usage_enabled,coalesce(w.balance,0),coalesce(w.reserved,0),coalesce((select sum(ws.amount) from wallet_settlements ws where ws.user_id=u.id and ws.status in ('pending','processing')),0) from users u left join user_wallets w on w.user_id=u.id where u.id=$1`, account.userID).Scan(&email, &name, &role, &avatarURL, &leaderboardOptIn, &leaderboardMaskName, &mustChangePassword, &dataUsageEnabled, &balance, &reserved, &pendingSettlement)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not load account")
		return
	}
	permissions := make([]string, 0, len(account.permissions))
	for permission := range account.permissions {
		permissions = append(permissions, permission)
	}
	sort.Strings(permissions)
	userID := userIDNumber(account.userID)
	writeJSON(w, http.StatusOK, map[string]any{"id": userID, "email": email, "name": name, "role": role, "avatar_url": avatarURL, "permissions": permissions, "balance": balance, "reserved": reserved, "pending_settlement": pendingSettlement, "leaderboard_opt_in": leaderboardOptIn, "leaderboard_mask_name": leaderboardMaskName, "data_usage_enabled": dataUsageEnabled, "must_change_password": mustChangePassword})
}

func (s *Service) updateAccountPreferences(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	var in struct {
		LeaderboardOptIn    *bool `json:"leaderboard_opt_in"`
		LeaderboardMaskName *bool `json:"leaderboard_mask_name"`
		DataUsageEnabled    *bool `json:"data_usage_enabled"`
	}
	if decode(r, &in) != nil || (in.LeaderboardOptIn == nil && in.LeaderboardMaskName == nil && in.DataUsageEnabled == nil) {
		writeError(w, http.StatusBadRequest, "invalid_request", "nothing to update")
		return
	}
	if in.LeaderboardOptIn != nil {
		if _, err := s.db.Exec(r.Context(), `update users set leaderboard_opt_in=$1 where id=$2`, *in.LeaderboardOptIn, account.userID); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "could not save preferences")
			return
		}
	}
	if in.LeaderboardMaskName != nil {
		if _, err := s.db.Exec(r.Context(), `update users set leaderboard_mask_name=$1 where id=$2`, *in.LeaderboardMaskName, account.userID); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "could not save preferences")
			return
		}
	}
	if in.DataUsageEnabled != nil {
		if _, err := s.db.Exec(r.Context(), `update users set data_usage_enabled=$1 where id=$2`, *in.DataUsageEnabled, account.userID); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "could not save preferences")
			return
		}
	}
	s.audit(r, "account.preferences_updated", "user", account.userID, map[string]any{"leaderboard_opt_in": in.LeaderboardOptIn, "leaderboard_mask_name": in.LeaderboardMaskName, "data_usage_enabled": in.DataUsageEnabled})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func validatePasswordChange(currentPassword, newPassword string) string {
	if currentPassword == "" || newPassword == "" {
		return "current_password and new_password are required"
	}
	if !validPasswordLength(newPassword) {
		return "new password must be between 8 and 72 characters"
	}
	if currentPassword == newPassword {
		return "new password must differ from the current password"
	}
	return ""
}

func (s *Service) changeAccountPassword(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	var in struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if decode(r, &in) != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "current_password and new_password are required")
		return
	}
	if msg := validatePasswordChange(in.CurrentPassword, in.NewPassword); msg != "" {
		writeError(w, http.StatusBadRequest, "invalid_request", msg)
		return
	}
	var passwordHash string
	err := s.db.QueryRow(r.Context(), `select password_hash from users where id=$1 and enabled and password_hash is not null`, account.userID).Scan(&passwordHash)
	if err != nil || !passwordMatches(passwordHash, in.CurrentPassword) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "current password is incorrect")
		return
	}
	newHash, err := hashPassword(in.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not secure password")
		return
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not update password")
		return
	}
	defer tx.Rollback(r.Context())
	result, err := tx.Exec(r.Context(), `update users set password_hash=$1,must_change_password=false where id=$2 and enabled and password_hash=$3 and exists(select 1 from user_sessions where user_id=$2 and token_hash=$4 and expires_at>now())`, newHash, account.userID, passwordHash, hashSecret(sessionToken(r)))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not update password")
		return
	}
	if result.RowsAffected() != 1 {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "account credentials changed; sign in again")
		return
	}
	if _, err = tx.Exec(r.Context(), `delete from user_sessions where user_id=$1 and token_hash<>$2`, account.userID, hashSecret(sessionToken(r))); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not revoke other sessions")
		return
	}
	if _, err = tx.Exec(r.Context(), `update user_sessions set reauthenticated_at=null where user_id=$1`, account.userID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not clear password verification")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not update password")
		return
	}
	s.audit(r, "account.password_changed", "user", account.userID, map[string]any{"other_sessions_revoked": true, "must_change_password_cleared": true})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Service) updateAccountProfile(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	var in struct {
		AvatarURL string `json:"avatar_url"`
	}
	if decode(r, &in) != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid profile")
		return
	}
	avatarURL := strings.TrimSpace(in.AvatarURL)
	if avatarURL != "" {
		if msg := validateAvatarDataURL(avatarURL); msg != "" {
			writeError(w, http.StatusBadRequest, "invalid_request", msg)
			return
		}
	}
	if _, err := s.db.Exec(r.Context(), `update users set avatar_url=$1 where id=$2`, avatarURL, account.userID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not save avatar")
		return
	}
	s.audit(r, "account.avatar_updated", "user", account.userID, nil)
	writeJSON(w, http.StatusOK, map[string]string{"avatar_url": avatarURL})
}

func (s *Service) accountKeys(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	rows, err := s.db.Query(r.Context(), `select k.id,k.name,k.key_prefix,k.expires_at,k.revoked_at,k.last_used_at,k.created_at,coalesce(k.group_id::text,''),coalesce(coalesce(g.display_name, g.name),''),k.secret_encrypted<>'',coalesce(k.subscription_id::text,''),case when s.id is null then '' when coalesce(t.name,'')='' then s.name else s.name||' · '||t.name end,coalesce(k.allowed_models,'{}') from api_keys k left join groups g on g.id=k.group_id left join user_subscriptions us on us.id=k.subscription_id left join subscription_tiers t on t.id=us.tier_id left join subscriptions s on s.id=t.subscription_id where k.user_id=$1 and k.workspace_id=$2 order by k.created_at desc`, account.userID, account.workspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id, name, prefix, groupID, groupName, subscriptionID, subscriptionName string
		var revealable bool
		var expires, revoked, used, created any
		var allowedModels []string
		if rows.Scan(&id, &name, &prefix, &expires, &revoked, &used, &created, &groupID, &groupName, &revealable, &subscriptionID, &subscriptionName, &allowedModels) == nil {
			data = append(data, map[string]any{"id": id, "name": name, "key_prefix": prefix, "group_id": groupID, "group_name": groupName, "subscription_id": subscriptionID, "subscription_name": subscriptionName, "expires_at": expires, "revoked_at": revoked, "last_used_at": used, "created_at": created, "revealable": revealable, "allowed_models": allowedModels})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (s *Service) validKeySubscription(ctx context.Context, userID, subscriptionRef string) (any, error) {
	subscriptionRef = strings.TrimSpace(subscriptionRef)
	if subscriptionRef == "" {
		return nil, nil
	}
	var subscriptionID string
	err := s.db.QueryRow(ctx, `select id::text from user_subscriptions where id::text=$1 and user_id=$2 and status='active' and (current_period_end is null or current_period_end>now())`, subscriptionRef, userID).Scan(&subscriptionID)
	if err != nil {
		return nil, err
	}
	return subscriptionID, nil
}

func (s *Service) createAccountKey(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	var in struct {
		Name           string   `json:"name"`
		ExpiresAt      string   `json:"expires_at"`
		GroupID        string   `json:"group_id"`
		SubscriptionID string   `json:"subscription_id"`
		AllowedModels  []string `json:"allowed_models"`
	}
	if decode(r, &in) != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "name is required")
		return
	}
	name := strings.TrimSpace(in.Name)
	if !validAPIKeyName(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "name must be 1-100 characters")
		return
	}
	expires, err := parseExpiry(in.ExpiresAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "expires_at must be RFC3339")
		return
	}
	allowedModels, err := normalizeAllowedModels(in.AllowedModels)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	secret, err := randomSecret("sk-xh-")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "key generation failed")
		return
	}
	id, err := randomID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "key generation failed")
		return
	}
	groupID, err := s.validKeyGroup(r.Context(), account.userID, in.GroupID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "group must belong to user")
		return
	}
	subscriptionID, err := s.validKeySubscription(r.Context(), account.userID, in.SubscriptionID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "subscription instance must be active and belong to the user")
		return
	}
	encryptedSecret, err := crypt(s.cfg.EncryptionKey, secret, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create API key")
		return
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create API key")
		return
	}
	defer tx.Rollback(r.Context())
	if err = lockAPIKeyCreation(r.Context(), tx, account, account.userID, false); err != nil {
		writeUserMutationError(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `insert into api_keys(id,user_id,name,key_prefix,secret_hash,secret_encrypted,expires_at,group_id,workspace_id,subscription_id,allowed_models) values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, id, account.userID, name, secret[:12], hashSecret(secret), encryptedSecret, expires, groupID, account.workspaceID, subscriptionID, allowedModels)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23514" {
			writeError(w, http.StatusForbidden, "workspace_access_denied", "workspace is unavailable or you are not a member")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create API key")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create API key")
		return
	}
	s.invalidateAPIKeyContext()
	s.audit(r, "api_key.created", "api_key", id, map[string]any{"user_id": account.userID, "name": name, "self_service": true, "allowed_models": allowedModels})
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "name": name, "key": secret, "expires_at": expires, "group_id": groupID, "subscription_id": subscriptionID, "allowed_models": allowedModels})
}

func (s *Service) setAccountKeyGroup(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	var in struct {
		GroupID string `json:"group_id"`
	}
	if decode(r, &in) != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "group_id is required")
		return
	}
	var exists bool
	if s.db.QueryRow(r.Context(), `select exists(select 1 from api_keys where id=$1 and user_id=$2 and workspace_id=$3)`, r.PathValue("id"), account.userID, account.workspaceID).Scan(&exists) != nil || !exists {
		writeError(w, http.StatusNotFound, "not_found", "API key not found")
		return
	}
	groupID, err := s.validKeyGroup(r.Context(), account.userID, in.GroupID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "group must belong to user")
		return
	}
	if _, err = s.db.Exec(r.Context(), `update api_keys set group_id=$1 where id=$2 and user_id=$3 and workspace_id=$4`, groupID, r.PathValue("id"), account.userID, account.workspaceID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not update API key group")
		return
	}
	s.invalidateAPIKeyContext()
	s.audit(r, "api_key.group_changed", "api_key", r.PathValue("id"), map[string]any{"group_id": groupID, "self_service": true})
	writeJSON(w, http.StatusOK, map[string]any{"group_id": groupID})
}

func (s *Service) updateAccountKey(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	var in struct {
		Name           string    `json:"name"`
		ExpiresAt      string    `json:"expires_at"`
		GroupID        string    `json:"group_id"`
		SubscriptionID string    `json:"subscription_id"`
		AllowedModels  *[]string `json:"allowed_models"`
	}
	if decode(r, &in) != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "name is required and must be at most 100 characters")
		return
	}
	name := strings.TrimSpace(in.Name)
	if !validAPIKeyName(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "name is required and must be at most 100 characters")
		return
	}
	expires, err := parseExpiry(in.ExpiresAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "expires_at must be RFC3339")
		return
	}
	groupID, err := s.validKeyGroup(r.Context(), account.userID, in.GroupID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "group must belong to user")
		return
	}
	subscriptionID, err := s.validKeySubscription(r.Context(), account.userID, in.SubscriptionID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "subscription instance must be active and belong to the user")
		return
	}
	var allowedModels any
	if in.AllowedModels != nil {
		models, err := normalizeAllowedModels(*in.AllowedModels)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
		allowedModels = models
	}
	result, err := s.db.Exec(r.Context(), `update api_keys set name=$1,expires_at=$2,group_id=$3,subscription_id=$4,allowed_models=coalesce($5,allowed_models) where id=$6 and user_id=$7 and workspace_id=$8 and revoked_at is null`, name, expires, groupID, subscriptionID, allowedModels, r.PathValue("id"), account.userID, account.workspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not update API key")
		return
	}
	if result.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "API key not found")
		return
	}
	var currentModels []string
	if err := s.db.QueryRow(r.Context(), `select coalesce(allowed_models,'{}') from api_keys where id=$1`, r.PathValue("id")).Scan(&currentModels); err != nil {
		currentModels = []string{}
	}
	s.invalidateAPIKeyContext()
	s.audit(r, "api_key.updated", "api_key", r.PathValue("id"), map[string]any{"name": name, "expires_at": expires, "group_id": groupID, "subscription_id": subscriptionID, "self_service": true})
	writeJSON(w, http.StatusOK, map[string]any{"id": r.PathValue("id"), "name": name, "expires_at": expires, "group_id": groupID, "subscription_id": subscriptionID, "allowed_models": currentModels})
}

// setAccountKeyModels restricts (or releases) the models an API key may call.
func (s *Service) setAccountKeyModels(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	var in struct {
		AllowedModels []string `json:"allowed_models"`
	}
	if decode(r, &in) != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "allowed_models must be an array of model names")
		return
	}
	allowedModels, err := normalizeAllowedModels(in.AllowedModels)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	result, err := s.db.Exec(r.Context(), `update api_keys set allowed_models=$1 where id=$2 and user_id=$3 and workspace_id=$4`, allowedModels, r.PathValue("id"), account.userID, account.workspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not update API key models")
		return
	}
	if result.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "API key not found")
		return
	}
	s.invalidateAPIKeyContext()
	s.audit(r, "api_key.models_changed", "api_key", r.PathValue("id"), map[string]any{"allowed_models": allowedModels, "self_service": true})
	writeJSON(w, http.StatusOK, map[string]any{"id": r.PathValue("id"), "allowed_models": allowedModels})
}

func (s *Service) revokeAccountKey(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	keyID := strings.TrimSpace(r.PathValue("id"))
	if keyID == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "key id is required")
		return
	}
	result, err := s.db.Exec(r.Context(), `update api_keys set revoked_at=coalesce(revoked_at, now()) where id=$1 and user_id=$2 and workspace_id=$3 and revoked_at is null`, keyID, account.userID, account.workspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not revoke API key")
		return
	}
	if result.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "API key not found")
		return
	}
	s.invalidateAPIKeyContext()
	s.audit(r, "api_key.revoked", "api_key", keyID, map[string]any{"self_service": true})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) revealAccountKey(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	keyID := strings.TrimSpace(r.PathValue("id"))
	if keyID == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "key id is required")
		return
	}
	var encrypted string
	err := s.db.QueryRow(r.Context(), `select secret_encrypted from api_keys where id=$1 and user_id=$2 and workspace_id=$3 and revoked_at is null`, keyID, account.userID, account.workspaceID).Scan(&encrypted)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "API key not found")
		return
	}
	if encrypted == "" {
		writeError(w, http.StatusNotFound, "not_recoverable", "this key was created before recovery was enabled and cannot be revealed")
		return
	}
	secret, err := crypt(s.cfg.EncryptionKey, encrypted, true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not decrypt API key")
		return
	}
	s.audit(r, "api_key.revealed", "api_key", keyID, map[string]any{"self_service": true})
	writeJSON(w, http.StatusOK, map[string]any{"key": secret})
}

func (s *Service) accountUsageSummary(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	var requests int64
	var prompt, completion int64
	var cost any
	err := s.db.QueryRow(r.Context(), `select count(*),coalesce(sum(rl.prompt_tokens),0),coalesce(sum(rl.completion_tokens),0),coalesce(sum(ur.cost),0) from request_logs rl left join usage_records ur on ur.request_id=rl.request_id where rl.workspace_id=$1 and rl.created_at>=date_trunc('month',now())`, account.workspaceID).Scan(&requests, &prompt, &completion, &cost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": requests, "tokens": prompt + completion, "cost": cost})
}

// accountUsageDaily aggregates token usage per local day for the daily chart on
// the account overview. It aggregates in the database (grouping by the client's
// UTC offset) instead of shipping raw request rows, so days do not silently drop
// out once a user's request count exceeds the latest-100 window used elsewhere.
func (s *Service) accountUsageDaily(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	days := 14
	if v := strings.TrimSpace(r.URL.Query().Get("days")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 400 {
			days = n
		}
	}
	offset := 0
	if v := strings.TrimSpace(r.URL.Query().Get("offset")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= -720 && n <= 840 {
			offset = n
		}
	}
	// Shifting by the client offset and reading the result as UTC wall-clock
	// yields the local day, independent of the session timezone. The window has
	// one day of slack so clients ahead of UTC still see a full window.
	rows, err := s.db.Query(r.Context(), `select (date_trunc('day', (rl.created_at + make_interval(mins => $2)) at time zone 'UTC'))::date as day,count(*),coalesce(sum(rl.prompt_tokens),0),coalesce(sum(rl.completion_tokens),0) from request_logs rl where rl.workspace_id=$1 and rl.created_at>=now()-make_interval(days => $3) group by day order by day`, account.workspaceID, offset, days+1)
	if err != nil {
		log.Printf("account usage daily: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var day time.Time
		var requests, prompt, completion int64
		if rows.Scan(&day, &requests, &prompt, &completion) == nil {
			data = append(data, map[string]any{"day": day.Format("2006-01-02"), "requests": requests, "prompt_tokens": prompt, "completion_tokens": completion})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (s *Service) accountUsage(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)

	model := strings.TrimSpace(r.URL.Query().Get("model"))
	groupName := strings.TrimSpace(r.URL.Query().Get("group_name"))
	keyName := strings.TrimSpace(r.URL.Query().Get("key_name"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	requestID := strings.TrimSpace(r.URL.Query().Get("request_id"))
	window := newUsageRateWindow(r, time.Now())

	args := []any{account.workspaceID}
	argIdx := 2
	where := []string{"rl.workspace_id=$1"}
	if model != "" {
		where = append(where, "rl.model ilike $"+strconv.Itoa(argIdx)+likeEscapeClause)
		args = append(args, "%"+escapeLikePattern(model)+"%")
		argIdx++
	}
	if groupName != "" {
		where = append(where, "coalesce(coalesce(g.display_name, g.name),'') ilike $"+strconv.Itoa(argIdx)+likeEscapeClause)
		args = append(args, "%"+escapeLikePattern(groupName)+"%")
		argIdx++
	}
	if keyName != "" {
		where = append(where, "ak.name ilike $"+strconv.Itoa(argIdx)+likeEscapeClause)
		args = append(args, "%"+escapeLikePattern(keyName)+"%")
		argIdx++
	}
	if requestID != "" {
		where = append(where, "rl.request_id ilike $"+strconv.Itoa(argIdx)+likeEscapeClause)
		args = append(args, escapeLikePattern(requestID)+"%")
		argIdx++
	}
	if status == "success" {
		where = append(where, "ur.status is null and rl.status_code>=200 and rl.status_code<400 and coalesce(rl.error_code,'')=''")
	} else if status == "failed" {
		where = append(where, "ur.status is null and (rl.status_code>=400 or coalesce(rl.error_code,'')<>'')")
	} else if status == "settled" {
		where = append(where, "ur.status='settled'")
	} else if status == "in_progress" {
		where = append(where, "false")
	}
	limited := len(where) == 1 && !window.filtered
	if window.start != nil {
		where = append(where, "rl.created_at>=$"+strconv.Itoa(argIdx))
		args = append(args, *window.start)
		argIdx++
	}
	where = append(where, "rl.created_at<=$"+strconv.Itoa(argIdx))
	args = append(args, window.end)
	from := ` from request_logs rl left join usage_records ur on ur.request_id=rl.request_id left join api_keys ak on ak.id=rl.api_key_id left join groups g on g.id=rl.group_id where ` + strings.Join(where, " and ")
	var requests, tokens int64
	var cost float64
	var first *time.Time
	if err := s.db.QueryRow(r.Context(), `select count(*),coalesce(sum(coalesce(rl.prompt_tokens,0)+coalesce(rl.completion_tokens,0)),0),coalesce(sum(ur.cost),0),min(rl.created_at)`+from, args...).Scan(&requests, &tokens, &cost, &first); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	rpm, tpm := window.rates(requests, tokens, first)
	stats := map[string]any{"requests": requests, "tokens": tokens, "cost": cost, "rpm": rpm, "tpm": tpm}

	// With filters the client expects the full matching set; without them keep
	// the original recent-100 default.
	query := `select rl.request_id,rl.model,coalesce(rl.prompt_tokens,0),coalesce(ur.cached_prompt_tokens,0),coalesce(rl.completion_tokens,0),coalesce(ur.cost,0),case when ur.status is not null then ur.status when rl.status_code>=400 or rl.error_code is not null then 'failed' else 'success' end,rl.created_at,rl.client_ip,rl.user_agent,case when rl.error_code is not null or rl.status_code>=400 then rl.error_detail else '' end,coalesce(ak.name,''),rl.subscription_covered,rl.duration_ms,rl.first_token_ms,coalesce(coalesce(g.display_name, g.name),''),coalesce(ur.usage_facts,'{}'::jsonb),coalesce(ur.billing_snapshot,'{}'::jsonb),rl.request_path,rl.upstream_path` + from + ` order by rl.created_at desc`
	if limited {
		query += " limit 100"
	}
	rows, err := s.db.Query(r.Context(), query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var requestID, model, status, clientIP, userAgent, errorDetail, keyName, groupName, requestPath, upstreamPath string
		var prompt, cached, completion, durationMs int
		var firstTokenMs *int
		var subscriptionCovered bool
		var cost, created any
		var facts, snapshot json.RawMessage
		if rows.Scan(&requestID, &model, &prompt, &cached, &completion, &cost, &status, &created, &clientIP, &userAgent, &errorDetail, &keyName, &subscriptionCovered, &durationMs, &firstTokenMs, &groupName, &facts, &snapshot, &requestPath, &upstreamPath) == nil {
			data = append(data, map[string]any{"request_id": requestID, "model": model, "prompt_tokens": prompt, "cached_prompt_tokens": cached, "completion_tokens": completion, "cost": cost, "status": status, "created_at": created, "client_ip": clientIP, "user_agent": userAgent, "error": errorDetail, "key_name": keyName, "subscription": subscriptionCovered, "duration_ms": durationMs, "first_token_ms": firstTokenMs, "group_name": groupName, "usage_facts": facts, "billing_snapshot": snapshot, "request_path": requestPath, "upstream_path": upstreamPath})
		}
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data, "stats": stats})
}

func (s *Service) accountLedger(w http.ResponseWriter, r *http.Request) {
	account := accountFromContext(r)
	data, err := s.walletLedger(r.Context(), account.userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}

func accountFromContext(r *http.Request) accountContext {
	return r.Context().Value(accountContextKey{}).(accountContext)
}

func (s *Service) optionalAccount(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		account := accountContext{}
		token := sessionToken(r)
		w.Header().Add("Vary", "Cookie")
		if token != "" {
			w.Header().Set("Cache-Control", "no-store")
			err := s.db.QueryRow(r.Context(), `select s.user_id,u.role,u.must_change_password from user_sessions s join users u on u.id=s.user_id where s.token_hash=$1 and s.expires_at>now() and u.enabled`, hashSecret(token)).Scan(&account.userID, &account.role, &account.mustChangePassword)
			if errors.Is(err, pgx.ErrNoRows) {
				account = accountContext{}
			} else if err != nil {
				writeError(w, http.StatusServiceUnavailable, "service_unavailable", "could not verify session")
				return
			}
		}
		next(w, r.WithContext(context.WithValue(r.Context(), accountContextKey{}, account)))
	})
}

func passwordChangeAllowedPath(path string) bool {
	switch path {
	case "/account/me", "/account/password", "/account/legal-consent", "/account/data-transfer-consent", "/auth/logout":
		return true
	default:
		return false
	}
}

func (s *Service) account(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		token := sessionToken(r)
		if token == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "account session required")
			return
		}
		// Session lookup and permission load are one query: every console request pays
		// this cost, and the permissions are a cheap correlated aggregate.
		var account accountContext
		account.sessionHash = hashSecret(token)
		var granted []string
		err := s.db.QueryRow(r.Context(), `select s.user_id,u.role,u.must_change_password,coalesce((select array_agg(p.permission) from user_permissions p where p.user_id=u.id),'{}'::text[]),s.reauthenticated_at from user_sessions s join users u on u.id=s.user_id where s.token_hash=$1 and s.expires_at>now() and u.enabled`, hashSecret(token)).Scan(&account.userID, &account.role, &account.mustChangePassword, &granted, &account.reauthenticatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "unauthorized", "invalid or expired session")
			return
		}
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "service_unavailable", "could not verify session")
			return
		}
		if account.mustChangePassword && !passwordChangeAllowedPath(r.URL.Path) {
			writeError(w, http.StatusForbidden, "password_change_required", "password change required before continuing")
			return
		}
		account.permissions = make(map[string]bool, len(granted))
		// Admins bypass the permission map entirely; leave it empty as before so
		// /account/me keeps reporting an implicit rather than an enumerated grant.
		if account.role != "admin" {
			for _, permission := range granted {
				account.permissions[permission] = true
			}
		}
		next(w, r.WithContext(context.WithValue(r.Context(), accountContextKey{}, account)))
	})
}

func accountHasPermission(account accountContext, permission string) bool {
	return account.role == "admin" || account.permissions[permission]
}

func (s *Service) permission(permission string, next http.HandlerFunc) http.Handler {
	return s.account(func(w http.ResponseWriter, r *http.Request) {
		account := r.Context().Value(accountContextKey{}).(accountContext)
		if !accountHasPermission(account, permission) {
			writeError(w, http.StatusForbidden, "forbidden", "missing permission: "+permission)
			return
		}
		next(w, r)
	})
}

func (s *Service) createSessionToken(ctx context.Context, userID string, verifiedHash ...string) (token string, expiresAt time.Time, err error) {
	token, err = randomSecret("xh_session_")
	if err != nil {
		return "", time.Time{}, err
	}
	id, err := randomID()
	if err != nil {
		return "", time.Time{}, err
	}
	expiresAt = time.Now().Add(7 * 24 * time.Hour)
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return "", time.Time{}, err
	}
	defer tx.Rollback(ctx)
	var currentHash string
	if err = tx.QueryRow(ctx, `select coalesce(password_hash,'') from users where id=$1 and enabled for update`, userID).Scan(&currentHash); err != nil {
		return "", time.Time{}, err
	}
	if len(verifiedHash) > 0 && !equalSecret(currentHash, verifiedHash[0]) {
		return "", time.Time{}, errInvalid
	}
	if _, err = tx.Exec(ctx, `insert into user_sessions(id,user_id,token_hash,expires_at) values($1,$2,$3,$4)`, id, userID, hashSecret(token), expiresAt); err != nil {
		return "", time.Time{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return "", time.Time{}, err
	}
	return token, expiresAt, nil
}

func (s *Service) createSession(w http.ResponseWriter, r *http.Request, userID string, status int, verifiedHash ...string) {
	token, expiresAt, err := s.createSessionToken(r.Context(), userID, verifiedHash...)
	if errors.Is(err, errInvalid) || errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "account credentials changed; sign in again")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create session")
		return
	}
	s.setSessionCookie(w, token, expiresAt)
	writeJSON(w, status, map[string]any{"expires_at": expiresAt})
}

func validPasswordLength(password string) bool {
	return len(password) >= 8 && len(password) <= 72
}

func validAccountInput(email, name, password string) bool {
	parsed, err := mail.ParseAddress(strings.TrimSpace(email))
	return err == nil && parsed.Address == strings.TrimSpace(email) && len(strings.TrimSpace(name)) > 0 && len(strings.TrimSpace(name)) <= 100 && validPasswordLength(password)
}

func validEmail(email string) bool {
	parsed, err := mail.ParseAddress(strings.TrimSpace(email))
	return err == nil && parsed.Address == strings.TrimSpace(email)
}

func validateAvatarDataURL(avatarURL string) string {
	if len(avatarURL) > 2<<20 || !strings.HasPrefix(avatarURL, "data:image/") {
		return "avatar must be an image smaller than 2 MB"
	}
	comma := strings.IndexByte(avatarURL, ',')
	if comma < 0 || !strings.HasSuffix(avatarURL[:comma], ";base64") {
		return "invalid avatar image"
	}
	mime := strings.TrimPrefix(strings.TrimSuffix(avatarURL[:comma], ";base64"), "data:")
	if !map[string]bool{"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true}[mime] {
		return "avatar must be PNG, JPEG, GIF, or WebP"
	}
	if _, err := base64.StdEncoding.DecodeString(avatarURL[comma+1:]); err != nil {
		return "invalid avatar image"
	}
	return ""
}
