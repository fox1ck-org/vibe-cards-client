package vibecards

import (
	"context"
	"errors"
	"fmt"
)

// AddUsageInput records where a card works (CardService.AddUsage).
type AddUsageInput struct {
	CardID string `json:"cardId"`
	// Where the card works: App and ExternalID are required; Operator names
	// who runs the thing (a person names only themselves; a service or an
	// admin names anyone). What the server fills (AddedBy, AddedAt) is not
	// sent.
	Usage Usage `json:"usage"`
	// Claim the card for this one thing: refused with ErrCardInUse when the
	// card already has a live usage of another (app, external id). The same
	// usage again is not a conflict. Of two exclusive claims of one card
	// exactly one wins — vibe-cards checks and writes under the card's lock.
	// False: the card may work for several things at once.
	Exclusive bool `json:"exclusive,omitempty"`
	// Sets the issuer's limits together with the usage, each only when given
	// (nil fields keep the card's). Held to the caller's frame as Update's
	// limits are; refused before anything is recorded.
	Limits *Limits `json:"limits,omitempty"`
}

// clientUsage keeps what the client says about a usage and drops what the
// server fills (who added it, when).
func clientUsage(u Usage) Usage {
	return Usage{App: u.App, ExternalID: u.ExternalID, URL: u.URL, Label: u.Label, Operator: u.Operator}
}

// AddUsage records where the card works — the client's thing it pays for.
// The card stays its owner's; its owner, an admin and the people it is
// shared with for USE (or a service acting for one of them) may add a usage.
// Idempotent by (card, app, external id): adding the same usage again
// updates its url, label and operator.
func (c *Client) AddUsage(ctx context.Context, in AddUsageInput) (*Card, error) {
	in.Usage = clientUsage(in.Usage)
	var out cardResponse
	if err := c.call(ctx, cardService+"AddUsage", in, &out, false); err != nil {
		return nil, err
	}
	return out.Card, nil
}

// ClaimFirstInput is "any free card like this": the filter picks the
// candidates, the rest is what the exclusive AddUsage records.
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
// claims the first one it can (AddUsage, Exclusive), moving to the next when another claim won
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
			card, err := c.AddUsage(ctx, AddUsageInput{CardID: list.Cards[i].ID, Usage: in.Usage, Exclusive: true, Limits: in.Limits})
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

func isAny(err error, of []error) bool {
	for _, s := range of {
		if errors.Is(err, s) {
			return true
		}
	}
	return false
}
