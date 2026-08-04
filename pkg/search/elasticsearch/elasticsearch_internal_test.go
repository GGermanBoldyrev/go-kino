package elasticsearch

import "testing"

func TestClose(t *testing.T) {
	t.Parallel()

	var c Client
	if err := c.Close(t.Context()); err != nil {
		t.Errorf("Close: %v", err)
	}
}
