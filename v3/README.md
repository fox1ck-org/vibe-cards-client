# vibe-cards-client/v3

Go client for the **cards.v2** API of
[vibe-cards](https://github.com/fox1ck-org/vibe-cards). Standard library only.

```go
import vibecards "github.com/fox1ck-org/vibe-cards-client/v3"

cards := vibecards.New(os.Getenv("VIBE_CARDS_URL"), os.Getenv("VIBE_CARDS_API_KEY"))
```

`New` returns **nil** without a URL and every method is nil-receiver safe
(`ErrNotConfigured`), so a service without the integration degrades instead of
panicking.

The repository root contains no Go module. Import this `/v3` module.

## The model in one paragraph

A card has an owner, labels, a note, the places it stands in, and usages
(where it works). Who may use a card is its owner and the people it is shared
with for USE; nobody "holds" it (holding — `Take`, `Return`, `Transfer`,
`Card.Holder`, `Filter.Holder` — is gone from vibe-cards and from v3). **AddUsage** with `Exclusive` claims a card
for one thing — refused with `ErrCardInUse` when the card already works for
another — and **RemoveUsage** forgets it when that thing is done; the card
stays its owner's. "Any free card labelled uk" is `List{labels: [uk],
in_use: false}` and an exclusive AddUsage of the one picked — `ClaimFirst`
does that and moves on when another claim won the race. Without `Exclusive`
a card works for several things at once.

## A service, for a person

```go
// The person who pressed the button, of their org, as this service's
// account of realm customers (WithTokenSource on the client). Requires the
// account's `on_behalf` scope in vibe-cards' ON_BEHALF_SCOPES.
ctx = vibecards.WithOnBehalf(ctx, orgID, buyerSub)
usage := vibecards.Usage{App: "vibe-accounts", ExternalID: accountID, URL: accountURL, Label: "UK-01"}

usage.Operator = &vibecards.Principal{Kind: vibecards.PrincipalPerson, ID: buyerSub} // who runs it

// The buyer's own free cards; the same with SharedWith: Me for the cards
// shared with them for USE.
card, err := cards.ClaimFirst(ctx, vibecards.ClaimFirstInput{
    Filter: vibecards.Filter{Labels: []string{"uk", "google"}, Owner: []string{vibecards.Me}},
    Limits: &vibecards.Limits{Total: ptr(vibecards.USD(30000))},
    Usage:  usage, // claimed exclusively for this account
})
switch {
case errors.Is(err, vibecards.ErrNoCardAvailable):
    // Nothing matching is free: issue one (cards.Issue — costs a fee), then
    // AddUsage{Exclusive: true} it.
case err != nil:
    return err
}

// Present it: a single-use ticket, redeemed at once. Never store the result.
since := time.Now()
details, err := cards.CardDetails(ctx, card.ID, &usage)
switch {
case errors.Is(err, vibecards.ErrCardUnreadable):
    // The issuer hides its details; the card is quarantined. Release it, claim another.
}
submitPaymentForm(details)

code, err := cards.WaitThreeDS(ctx, card.ID, since, 2*time.Minute) // nil, nil: nothing arrived

// Done with it (the account died, funding replaced): the card stays its owner's.
_, err = cards.RemoveUsage(ctx, card.ID, usage.App, usage.ExternalID, "account died")
```

Under `WithOnBehalf` the service **is that person** to vibe-cards: it sees and
may use what the person sees and may use, with the account's scopes on top
(`pan:redeem`, naming the operator of a usage), never an admin's reach; `Me` in a
filter or principal is the person too. A `vck_` key acts for nobody: it sees
only what was shared with it.

## Find a card by where it works

No need to keep card ids: the usage you added is the key.

```go
list, err := cards.List(ctx, vibecards.ListInput{Filter: vibecards.Filter{
    UsageApp: "vibe-fb", UsageExternalID: adAccountID, // or UsageApp alone: every card working for you
}})
```

A removed usage (`RemoveUsage`) no longer selects its card. `InUse: &true`
is every card working for something; `&false` the free ones.

## A card's money

`Card.Summary` is the card's money as the server computed it — the same
numbers the card's panel in Cards shows; show them, never derive a «left» of
your own. `Kind` says how to tell it: `CardSummaryLimit` — `SpentToday` of
`DailyLimit` (`DailyLeft` today), `LimitLeft` of `LimitTotal`, `SpentTotal`;
`CardSummaryTopUp` — `OnCardUSD` on the card, topped up to `TopUpToUSD`.
Amounts are in the card's currency, a top-up balance and level in USD; a
limit the card does not have is nil. `AsOf` is when the issuer gave the
numbers (the balance on a top-up card, the last sync on a limit card). A
server that sends no summary leaves `Summary` nil.

## Where a card stands, its note, its labels' colours

`Card.Places` is up to three places the card stands in (accounts of other
products that pay with it), the worst state first (`PlaceDead`, then
`PlaceUnknown`, then `PlaceAlive`); `Card.PlacesTotal` counts them all. Each place
says why it is in its state as a code, `ReasonCode` (`PlaceReasonSwitchedOff`,
`PlaceReasonUnderReview`, …; `PlaceReasonUnspecified`: word the state alone),
which the client words in the reader's language, and `Since` — since when
(«switched off 05.12 at 14:32»; nil when unknown). They
are known only where the organisation connected a places adapter:
`CardList.PlacesConnected` false means "nothing tells" — show nothing rather
than "nowhere". `Filter.HasPlaces` and `Filter.PlaceStates` select by them.

`Card.Note` is the card's one note («BM is not created»), seen by everybody
who sees the card; `SetNote(ctx, id, text)` writes it, an empty text takes it
off (`BulkSetNote` over many). `ListLabels` gives each label's `Color` 1…8 —
the kit's chart-1 … chart-8 — once for a whole page of cards. `UsageExternalID` without `UsageApp` is refused.

## Why a card is stopped, what replaced it, how old it is

`Card.StatusReason` says who stopped a card and who can start it again:
`USER_PAUSED` (a person; Resume), `PLATFORM_HOLD` (a person, but the issuer
cannot stop cards — it still spends there), `RULE_PAUSED` (a rule's breach;
lifts by itself), `ISSUER_BLOCKED` (the issuer's own block — nothing here lifts
it, so replace the card: `card.IssuerBlocked()`), `QUARANTINE`, `REPLACED`.
A reissued card is CLOSED with `ReplacedBy` (id, last4, when linked); its
successor carries `Replaces`. `SyncedAt` is when the issuer's record of the
card was last read — "issuer data N ago".

## Errors

Every refusal is a `*vibecards.Error` carrying the server's
`google.rpc.ErrorInfo.reason`. Branch with `errors.Is` — never on the message:

| reason | error | what to do |
|---|---|---|
| `card_in_use` | `ErrCardInUse` | it works for another thing — claim another |
| `card_not_active` | `ErrCardNotActive` | paused / quarantined / closed |
| `not_shared_for_use` | `ErrNotSharedForUse` | the person may only VIEW it |
| `card_unreadable` | `ErrCardUnreadable` | quarantined — release, claim another |
| `grant_spent` | `ErrGrantSpent` | ticket expired or already redeemed |
| `in_progress` | `ErrInProgress` | retry with the **same** request id |
| `issuer_unsupported` | `ErrIssuerUnsupported` | `err.(*Error).MissingCapability()` names it |

…and one `Err*` for every other `cards.v2.ErrorReason` (`ReasonOf(err)` gives
the raw reason). `ErrUnauthenticated` / `ErrPermissionDenied` match by Connect
code.

## A backend for a person's screen

```go
ctx = vibecards.WithToken(ctx, personAccessToken) // the caller's own token
list, err := cards.List(ctx, vibecards.ListInput{
    Filter: vibecards.Filter{Owner: []string{vibecards.Me}}, OrderBy: "-spent_today",
})
n, err := cards.RevealNumber(ctx, cardID) // people only, on the record
```

A vibe-desk token (`azp = vibe-desk`, admitted by `READER_ACCEPTED_AZP`) opens
the reads only — `List`, `Get`, `ListChanges`; everything that changes a card
answers `ErrUnauthenticated` to it.

## Bulk over a whole organisation

Up to 1000 selected cards `Bulk` applies the action and answers the outcome.
Beyond that it answers at once with an operation to follow:

```go
res, err := cards.Bulk(ctx, vibecards.BulkInput{Filter: vibecards.Filter{Labels: []string{"uk"}}, Action: vibecards.BulkPause})
if res.Background() {
    for {
        op, err := cards.GetBulkOperation(ctx, res.OperationID) // starter or admin only
        if err != nil || op.State.Finished() { break }
        time.Sleep(5 * time.Second) // op.Done of op.Total
    }
}
```

## What is covered

Card (Issue, Get, List, Update, Pause, Resume, Close, Bulk, GetBulkOperation,
RevealNumber, ListChanges, SetNote, AddUsage, ClaimFirst, RemoveUsage),
Label (ListLabels), Share (Share, Unshare, ListShares), Pan (IssueGrant,
Redeem, CardDetails, WaitThreeDS), Spend (Query), Issuing (TopUp — money to a
person's account at the issuer; raising one card's limit is `Update` with
`Limits`).
Creating and recolouring labels, rules and the rest of the issuing settings
are the console's business and are not wrapped.

## Conformance

`conformance/` is a separate module (connect-go and the generated code never
reach a consumer). It holds a copy of vibe-cards' `proto/cards/v2`, Go code
generated from it with **pinned** buf plugins, and a test that runs this client
against those handlers with a strict JSON decoder, under both vibe-cards'
production codec and canonical protojson. It also fails when the proto gains
an `ErrorReason` the client has no error for.

Refresh after a cards.v2 change (from a vibe-cards checkout at the new commit):

```sh
cp ../../../finance/vibe-cards/proto/cards/v2/*.proto conformance/proto/cards/v2/
cp ../../../finance/vibe-cards/proto/vibe/api/v1/api.proto conformance/proto/vibe/api/v1/
cd conformance/proto && buf generate && cd .. && go test ./...
```

The copy is the whole of vibe-cards' `proto/cards/v2` (and the `vibe.api.v1`
options it imports) at vibe-cards 3910e2c (#307: HoldingService removed,
holder fields reserved, `CardPlace.reason_code`/`since`). A deprecated
`ErrorReason` (nothing answers it) has no `Err*` of its own: it arrives as a
plain `*Error` with its word.

## Releasing

Tag in lockstep with the vibe-cards API it speaks to. The module lives in the
`v3/` major-version subdirectory, so its tags have no prefix:

```sh
git tag v3.0.1 && git push origin v3.0.1
```

## Issuer references

`ListAccounts(ctx)` reads the organisation's own issuer connections (kind, name,
balance and capabilities), without credentials. It needs organisation-wide
issuing read access. `Card.IssuerAccountID` joins a card to an account.

`Transaction.IssuerReference` is the issuer's stable operation identifier,
available with OWN issuing read access and empty in PLATFORM mode or when
unknown. Keep it distinct from `Transaction.ID`, the card service's identifier.

A platform service account (realm customers, trusted by vibe-cards'
`ON_BEHALF_TRUSTED`) acts for a person with `v2.WithOnBehalf(ctx, orgID,
personSub)` and its own token — `v2.WithTokenSource` on the client (asked on
every call that carries no `WithToken`; cache it, e.g. `oauth2.ReuseTokenSource`)
or `v2.WithToken` on the context:

```go
cards := vibecards.New(url, "", vibecards.WithTokenSource(func(ctx context.Context) (string, error) {
    t, err := sa.Token() // client credentials of realm customers
    if err != nil {
        return "", err
    }
    return t.AccessToken, nil
}))
card, err := cards.Get(vibecards.WithOnBehalf(ctx, orgID, buyerSub), cardID)
```

It sends `X-On-Behalf-Org` and `X-On-Behalf-Sub`, and the call runs as that
person of that org (their Cards role from console). What else the account may
do is vibe-cards' `ON_BEHALF_SCOPES` for it: none — only `List` and `Spend`
(CardService.List, SpendService.Query); `on_behalf` — every call, with a
service's reach (claim a card for a person, name who runs a usage);
`pan:redeem` — `CardDetails`. Any caller it does not trust is refused. Both org
and person are required; a call missing either fails before any request. No
role or email is sent. Resolve a historical subject of another realm through
the identity directory first.
