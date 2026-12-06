package vibecards

import "context"

const labelService = "/cards.v2.LabelService/"

// Label is one of the organisation's labels. Cards carry labels by name
// (Card.Labels); a label's colour is here.
type Label struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Cards the caller can see that carry it.
	CardCount int32 `json:"cardCount"`
	// 1…8: the n-th of the eight chart tones of the design kit (chart-1 …
	// chart-8). Every label has one; 0 only from a server that predates
	// colours.
	Color int32 `json:"color"`
}

// ListLabels reads the organisation's labels with their colours — one call
// colours every label name of a page of cards.
func (c *Client) ListLabels(ctx context.Context) ([]Label, error) {
	var out struct {
		Labels []Label `json:"labels"`
	}
	if err := c.call(ctx, labelService+"ListLabels", struct{}{}, &out, false); err != nil {
		return nil, err
	}
	return out.Labels, nil
}
