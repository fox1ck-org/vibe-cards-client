package vibecards

import (
	"context"
	"fmt"
)

// addUsageRequest is cards.v2.CardServiceAddUsageRequest.
type addUsageRequest struct {
	CardID    string  `json:"cardId"`
	Usage     Usage   `json:"usage"`
	Exclusive bool    `json:"exclusive,omitempty"`
	Limits    *Limits `json:"limits,omitempty"`
}

// clientUsage keeps what the client says about a usage and drops what the
// server fills (who added it, when, for whom).
func clientUsage(u Usage) Usage {
	return Usage{App: u.App, ExternalID: u.ExternalID, URL: u.URL, Label: u.Label, Operator: u.Operator}
}

func (c *Client) addUsage(ctx context.Context, in addUsageRequest) (*Card, error) {
	in.Usage = clientUsage(in.Usage)
	var out cardResponse
	if err := c.call(ctx, cardService+"AddUsage", in, &out, false); err != nil {
		return nil, err
	}
	return out.Card, nil
}

// AddUsage records where the card works — the client's thing it pays for —
// without claiming it: the card may work for several things at once. The
// card stays its owner's; its owner, an admin and the people it is shared
// with for USE (or a service acting for one of them) may add a usage.
// Idempotent by (card, app, external id): adding the same usage again
// updates its url, label and operator.
func (c *Client) AddUsage(ctx context.Context, cardID string, u Usage) (*Card, error) {
	return c.addUsage(ctx, addUsageRequest{CardID: cardID, Usage: u})
}

// ClaimInput claims one card for one thing.
type ClaimInput struct {
	CardID string
	// Where the card will work: App and ExternalID are required; Operator
	// names who runs the thing (a person names only themselves; a service or
	// an admin names anyone).
	Usage Usage
	// Sets the issuer's limits together with the usage, each only when given
	// (nil fields keep the card's). Held to the caller's frame as Update's
	// limits are; refused before anything is recorded.
	Limits *Limits
}

// Claim records the usage exclusively: it is refused with ErrCardInUse when
// the card already works for another thing (a live usage of another app or
// external id). The same usage again is not a conflict. Of two claims of one
// card exactly one wins — vibe-cards checks and writes under the card's lock.
func (c *Client) Claim(ctx context.Context, in ClaimInput) (*Card, error) {
	return c.addUsage(ctx, addUsageRequest{CardID: in.CardID, Usage: in.Usage, Exclusive: true, Limits: in.Limits})
}

// ClaimFirstInput is "any free card like this": the filter picks the
// candidates, the rest is what Claim records.
type ClaimFirstInput struct {
	// Narrows the candidates. InUse is forced to false; Status defaults to
	// ACTIVE. Filters run with the CALLER's visibility — under WithOnBehalf,
	// the person's: their cards and what was shared with them; narrow further
	// with Owner or SharedWith. A card the person may not use is skipped.
	Filter Filter
	// Sort order of the candidates; empty: newest first.
	OrderBy string
	Usage   Usage
	Limits  *Limits
	// MaxAttempts bounds how many candidates are tried; 0 means 20.
	MaxAttempts int
}

// claimSkippable are the refusals that mean "not this card, try the next
// one" to ClaimFirst: another claim won the race, the card stopped being
// active, it went away, or it is visible to the caller but not usable.
var claimSkippable = []error{ErrCardInUse, ErrCardNotActive, ErrNotFound, ErrNotSharedForUse}

// ClaimFirst lists the free cards (no live usage) that match the filter and
// claims the first one it can, moving to the next when another claim won
// the race (ErrCardInUse) or the card stopped being usable. It answers
// ErrNoCardAvailable when none could be claimed; any other refusal stops it.
func (c *Client) ClaimFirst(ctx context.Context, in ClaimFirstInput) (*Card, error) {
	if c == nil {
		return nil, ErrNotConfigured
	}
	f := in.Filter
	free := false
	f.InUse = &free
	if len(f.Status) == 0 {
		f.Status = []CardStatus{CardStatusActive}
	}
	budget := in.MaxAttempts
	if budget <= 0 {
		budget = 20
	}
	tried := 0
	page := Page{Size: 50}
	for {
		list, err := c.List(ctx, ListInput{Filter: f, Page: page, OrderBy: in.OrderBy})
		if err != nil {
			return nil, err
		}
		for i := range list.Cards {
			if tried == budget {
				return nil, fmt.Errorf("%w: %d candidates tried", ErrNoCardAvailable, tried)
			}
			tried++
			card, err := c.Claim(ctx, ClaimInput{CardID: list.Cards[i].ID, Usage: in.Usage, Limits: in.Limits})
			if err == nil {
				return card, nil
			}
			if !isAny(err, claimSkippable) {
				return nil, err
			}
		}
		if list.NextPageToken == "" {
			return nil, fmt.Errorf("%w: %d candidates tried", ErrNoCardAvailable, tried)
		}
		page.Token = list.NextPageToken
	}
}

// RemoveUsage forgets one usage, and only that one: the card, its limits and
// its other usages stay. Removing a usage the card does not have is not an
// error. Who may: as AddUsage.
func (c *Client) RemoveUsage(ctx context.Context, cardID, app, externalID, reason string) (*Card, error) {
	in := map[string]string{"cardId": cardID, "app": app, "externalId": externalID, "reason": reason}
	var out cardResponse
	if err := c.call(ctx, cardService+"RemoveUsage", in, &out, false); err != nil {
		return nil, err
	}
	return out.Card, nil
}
