// Package vibecards is the Go client for the cards.v2 API of vibe-cards.
//
// cards.v2 is the card model as a person thinks about it: a card, whose it
// is, who it is shared with, where it is used and where it stands. There are
// no pools, no "free cards" to draw and no holder any more:
//
//   - AddUsage records that a card works for a thing; with Exclusive it
//     claims the card for that one thing and is refused with ErrCardInUse
//     when the card works for another. "Any free card labelled uk" is List
//     with that filter and InUse false, then an exclusive AddUsage of the one
//     picked — ClaimFirst does exactly that and moves to the next card when
//     another claim won the race. RemoveUsage forgets one. Usages are four opaque
//     strings the client chooses (app, external id, url, label) and the
//     operator who runs the thing.
//   - Card.Places is where the card stands (from the organisation's places
//     adapter), Card.Note its one note (SetNote), ListLabels the labels'
//     colours.
//   - A SERVICE presents a card with a single-use ticket: IssueGrant, then
//     Redeem at once (CardDetails does both). A 3DS code is WaitThreeDS.
//   - Share gives a person VIEW or USE of a card, of a label, or of all of
//     an owner's cards; ISSUE (all of a person's cards, to a person) also
//     lets that assistant issue new cards in the owner's name.
//   - Take, TakeFirst, Return and Transfer (holding) are deprecated and go
//     away with vibe-cards' HoldingService.
//
// Refusals are *Error values carrying the server's google.rpc.ErrorInfo
// reason. Branch with errors.Is against the Err* reasons (ErrCardInUse,
// ErrCardNotActive, ErrCardUnreadable, …) — never on the
// message text.
//
// A service that acts for a person says so per call with WithOnBehalf (its
// service account's token from WithTokenSource); a service forwarding a
// person's own token (a BFF) uses WithToken. Both are context values, so one
// Client serves every caller.
//
// Like v1, the package has no dependencies beyond the standard library: it
// speaks Connect's unary JSON protocol directly, so importing it adds
// nothing to a consumer's module graph. The conformance module next to it
// proves the wire format against handlers generated from the same proto.
//
// Every method is nil-receiver safe and answers ErrNotConfigured on a nil
// Client, which is what New returns without a base URL — a service with no
// card integration degrades instead of panicking.
package vibecards
