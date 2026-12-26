package app

import (
	"context"
	"sync"
)

type gatewayAccess struct {
	needsConsent                          bool
	subscription                          subscriptionAccess
	consentErr, quotaErr, subscriptionErr error
}

func (s *Service) gatewayPreflight(ctx context.Context, key keyContext, model string) gatewayAccess {
	qk := quotaRouteKey{userID: key.userID, keyID: key.keyID, model: model}
	if _, ok := s.quotaAbsentCache.lookup(qk); ok {
		if subscription, ok := s.subscriptionCache.lookup(subscriptionKeyFor(key, model)); ok {
			needsConsent, err := s.requiresDataTransferConsent(ctx, key.userID, model)
			return gatewayAccess{needsConsent: needsConsent, consentErr: err, subscription: subscription}
		}
	}
	var result gatewayAccess
	var wg sync.WaitGroup
	wg.Go(func() { result.needsConsent, result.consentErr = s.requiresDataTransferConsent(ctx, key.userID, model) })
	wg.Go(func() { result.quotaErr = s.checkQuota(ctx, key, model) })
	result.subscription, result.subscriptionErr = s.subscriptionCoversModel(ctx, key, model)
	wg.Wait()
	return result
}
