package vibecards

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// Money is an amount in the currency's minor units (cents for USD).
type Money struct {
	Minor int64
	// ISO 4217, upper case.
	Currency string
}

// USD is an amount in US cents.
func USD(cents int64) Money { return Money{Minor: cents, Currency: "USD"} }

// String renders "12.34 USD" for two-decimal currencies, the format logs
// and journals read best.
func (m Money) String() string {
	sign, v := "", m.Minor
	if v < 0 {
		sign, v = "-", -v
	}
	return fmt.Sprintf("%s%d.%02d %s", sign, v/100, v%100, m.Currency)
}

type wireMoney struct {
	Minor    json.RawMessage `json:"minor"`
	Currency string          `json:"currency"`
}

// MarshalJSON writes minor as protojson writes an int64: a string.
func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Minor    string `json:"minor"`
		Currency string `json:"currency"`
	}{strconv.FormatInt(m.Minor, 10), m.Currency})
}

// UnmarshalJSON reads minor as a string or a number.
func (m *Money) UnmarshalJSON(b []byte) error {
	var w wireMoney
	if err := json.Unmarshal(b, &w); err != nil {
		return err
	}
	m.Currency = w.Currency
	m.Minor = 0
	raw := bytes.Trim(bytes.TrimSpace(w.Minor), `"`)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil
	}
	n, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		return fmt.Errorf("money.minor: %w", err)
	}
	m.Minor = n
	return nil
}

// Principal is whoever acts or is acted for.
type Principal struct {
	Kind PrincipalKind `json:"kind"`
	// PERSON: the subject id; SERVICE: the key's principal id; ORG: the org id.
	ID string `json:"id"`
	// A name to show, filled by the server; ignored on input.
	Label string `json:"label,omitempty"`
}

// Person is the principal for a person's subject id (Keycloak sub).
func Person(sub string) Principal { return Principal{Kind: PrincipalPerson, ID: sub} }

// Service is the principal for a service key's principal id.
func Service(id string) Principal { return Principal{Kind: PrincipalService, ID: id} }

// Filter value with a meaning of its own.
const (
	// Me is the caller — for a service under WithOnBehalf, the person it acts
	// for; for a service on its own, the service.
	Me = "me"
)

// Filter is the ONE card filter, the same in List, Bulk, ListChanges and
// Spend.Query. Every field narrows; empty fields do not filter; nothing
// widens what the caller may see.
type Filter struct {
	// Cards carrying ALL of these labels.
	Labels []string `json:"labels,omitempty"`
	// Owner principal ids; Me is the caller.
	// "My cards" is Owner = Me together with SharedWith = Me.
	Owner  []string     `json:"owner,omitempty"`
	Status []CardStatus `json:"status,omitempty"`
	// Cards shared with these principals (directly, by label or as all of
	// the owner's cards).
	SharedWith []string `json:"sharedWith,omitempty"`
	// Cards changed at or after this instant.
	UpdatedSince *time.Time `json:"updatedSince,omitempty"`
	// Free text over last four, card name, owner's name, the card's note and
	// the names of the places it stands in.
	Query            string   `json:"query,omitempty"`
	CardIDs          []string `json:"cardIds,omitempty"`
	IssuerAccountIDs []string `json:"issuerAccountIds,omitempty"`
	// Cards with a live usage of this client application (Usage.App) —
	// "which cards work for my things?".
	UsageApp string `json:"usageApp,omitempty"`
	// With UsageApp: the card(s) working for this one thing of it
	// (Usage.ExternalID). Without UsageApp the server refuses it.
	UsageExternalID string `json:"usageExternalId,omitempty"`
	// true: cards standing in at least one place (Card.PlacesTotal > 0);
	// false: cards standing nowhere yet. Nil does not filter. Places are known
	// only where the organisation connected a places adapter
	// (CardList.PlacesConnected).
	HasPlaces *bool `json:"hasPlaces,omitempty"`
	// Cards with at least one place in one of these states.
	PlaceStates []PlaceState `json:"placeState,omitempty"`
	// true: cards with at least one live usage — working for something now;
	// false: cards with none. Nil does not filter.
	InUse *bool `json:"inUse,omitempty"`
}

// Page asks for one page of a list. Zero values are the server's defaults.
type Page struct {
	Size  int32  `json:"pageSize,omitempty"`
	Token string `json:"pageToken,omitempty"`
}

type pageResponse struct {
	NextPageToken string `json:"nextPageToken"`
	TotalCount    int32  `json:"totalCount"`
}

// Limits are what the ISSUER holds. A day, a week, a country are rules.
type Limits struct {
	// Nil: no limit at the issuer.
	Total *Money `json:"total,omitempty"`
	// Only where the issuer holds per-transaction limits.
	PerTxn *Money `json:"perTxn,omitempty"`
}

// Usage is where a card works. App, ExternalID, URL and Label come from the
// client and mean nothing to vibe-cards; the rest is filled by the server.
type Usage struct {
	// The client application, as it names itself ("vibe-accounts").
	App string `json:"app"`
	// The client's own id of the thing the card pays for.
	ExternalID string `json:"externalId"`
	// A link to open that thing in the client.
	URL string `json:"url,omitempty"`
	// What to call it ("Google Ads · 812-…-4410").
	Label string `json:"label,omitempty"`

	AddedBy *Principal `json:"addedBy,omitempty"`
	AddedAt *time.Time `json:"addedAt,omitempty"`
	// The person who works the thing the card pays for (the ad account's
	// buyer). Charges on the card while this usage is live are that person's
	// spend (GroupByPerson, SpendQuery.SpentBy). A PERSON; only an admin, a
	// service or that person may name it.
	Operator *Principal `json:"operator,omitempty"`
}

// Card is a card as everyone sees it. It never carries the number.
type Card struct {
	ID       string `json:"id"`
	OrgID    string `json:"orgId"`
	Last4    string `json:"last4"`
	Name     string `json:"name"`
	BIN      string `json:"bin"`
	Network  string `json:"network"`
	Currency string `json:"currency"`

	Status CardStatus `json:"status"`
	// Why the status is what it is, in words.
	StatusNote string `json:"statusNote"`
	// Who the card is: it, and the people it is shared with for USE, use
	// it; where it works is Usages.
	Owner  Principal `json:"owner"`
	Labels []string  `json:"labels"`
	Limits Limits    `json:"limits"`

	SpentTotal Money `json:"spentTotal"`
	// completed + pending − refunded since local midnight in the
	// organisation's report time zone.
	SpentToday Money `json:"spentToday"`
	// The tightest per-card daily limit rule reaching the card; nil: none.
	DailyLimit *Money `json:"dailyLimit"`

	// Empty in the PLATFORM issue mode.
	IssuerAccountID *string `json:"issuerAccountId"`
	Usages          []Usage `json:"usages"`
	// What the card's issuer can do: "pause", "close", "limit_total",
	// "limit_per_txn", "rename", "number", "three_ds".
	Capabilities []string `json:"capabilities"`

	// Why the status is what it is, as a fact to act on: an
	// ISSUER_BLOCKED card is to be replaced, a person's or a rule's pause
	// is not.
	StatusReason CardStatusReason `json:"statusReason"`
	// The card the issuer reissued this one as (CLOSED, REPLACED); nil when
	// it was not reissued.
	ReplacedBy *CardLink `json:"replacedBy"`
	// The card this one was reissued from; nil when it is nobody's
	// successor.
	Replaces *CardLink `json:"replaces"`
	// When the issuer's record of the card (status, limits, spend) was last
	// read; nil: never synced since it was issued.
	SyncedAt *time.Time `json:"syncedAt"`

	// The card's one note (SetNote); nil when it has none.
	Note *CardNote `json:"note"`
	// Where the card stands: up to three places, the worst state first (DEAD,
	// then UNKNOWN, then ALIVE), as the organisation's places adapter last
	// said. Empty where nothing is connected or the card stands nowhere.
	Places []CardPlace `json:"places"`
	// How many places the card stands in, all of them (Places holds at most
	// three).
	PlacesTotal int32 `json:"placesTotal"`
	// The card's money as every screen tells it, computed by the server
	// once; nil from a server that does not send it. Show it, never derive
	// a «left» of your own.
	Summary *CardSummary `json:"summary"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// CardSummary is cards.v2.CardSummary: a card's money. Spend and limit
// amounts are in the card's currency; a top-up card's balance and level are
// in USD.
type CardSummary struct {
	Kind       CardSummaryKind `json:"kind"`
	SpentToday Money           `json:"spentToday"`
	// The day's limit and what it leaves today; nil without a daily limit.
	DailyLimit *Money `json:"dailyLimit"`
	DailyLeft  *Money `json:"dailyLeft"`
	// The issuer's limit and what it leaves after everything spent; nil
	// without a limit.
	LimitTotal *Money `json:"limitTotal"`
	LimitLeft  *Money `json:"limitLeft"`
	SpentTotal Money  `json:"spentTotal"`
	// TOP-UP only: what is on the card and the level it is topped up to.
	OnCardUSD  *Money `json:"onCardUsd"`
	TopUpToUSD *Money `json:"topupToUsd"`
	// When the issuer gave the numbers: the balance on a top-up card, the
	// last sync on a limit card. Nil: never read.
	AsOf *time.Time `json:"asOf"`
}

// CardNote is the one note of a card («the BM is not created»), seen by
// everybody who sees the card.
type CardNote struct {
	Text      string    `json:"text"`
	UpdatedBy Principal `json:"updatedBy"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// CardPlace is one place a card stands in — an account of another product
// that pays with it — in the words of the organisation's places adapter.
type CardPlace struct {
	Name string `json:"name"`
	// Where to open the place; may be empty.
	URL   string     `json:"url"`
	State PlaceState `json:"state"`
	// How sure the adapter is that this card is the one in the place.
	Link PlaceLink `json:"link"`
	// When the adapter last read the place; nil when unknown.
	SeenAt *time.Time `json:"seenAt"`
	// Why the state is what it is, as a code to word in the reader's
	// language; PlaceReasonUnspecified: nothing said — word the state alone.
	ReasonCode PlaceReason `json:"reasonCode"`
	// Since when the place is in its state («switched off 05.12 at 14:32»);
	// nil when the adapter does not know.
	Since *time.Time `json:"since"`
}

// CardLink names the other card of a reissue.
type CardLink struct {
	CardID string `json:"cardId"`
	Last4  string `json:"last4"`
	// When the two cards were linked; nil when unknown.
	At *time.Time `json:"at"`
}

// IssuerBlocked reports a card the issuer itself stopped: nothing in the
// platform lifts it, so a client that needs a working card replaces it.
func (c *Card) IssuerBlocked() bool {
	return c != nil && c.StatusReason == CardStatusReasonIssuerBlocked
}

// InUse reports whether the card works for something now: it has a live
// usage.
func (c *Card) InUse() bool { return c != nil && len(c.Usages) > 0 }

// Can reports whether the card's issuer has a capability.
func (c *Card) Can(capability string) bool {
	if c == nil {
		return false
	}
	for _, s := range c.Capabilities {
		if s == capability {
			return true
		}
	}
	return false
}

// UsageOf is the card's usage for (app, externalID), or nil.
func (c *Card) UsageOf(app, externalID string) *Usage {
	if c == nil {
		return nil
	}
	for i := range c.Usages {
		if c.Usages[i].App == app && c.Usages[i].ExternalID == externalID {
			return &c.Usages[i]
		}
	}
	return nil
}

// HolderData is the cardholder name and address a merchant that checks the
// address (AVS) is given.
type HolderData struct {
	Name   string `json:"name"`
	Street string `json:"street"`
	City   string `json:"city"`
	State  string `json:"state"`
	Zip    string `json:"zip"`
	// ISO 3166-1 alpha-2.
	Country string `json:"country"`
}

// CardChange is one entry of a card's journal.
type CardChange struct {
	ID     string `json:"id"`
	CardID string `json:"cardId"`
	// "card.issued", "usage.added", "card.note_set", "number.granted", …
	// A new kind is an addition; show unknown kinds as text.
	Kind  string    `json:"kind"`
	Actor Principal `json:"actor"`
	// The person a service acted for, when it said.
	OnBehalfOf *Principal `json:"onBehalfOf"`
	Summary    string     `json:"summary"`
	At         time.Time  `json:"at"`
}
