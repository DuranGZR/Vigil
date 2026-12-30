package notify

import "context"

// Clipboard writes text to the host system clipboard.
type Clipboard interface {
	Copy(ctx context.Context, text string) error
}

// SystemClipboard copies UTF-8 text using the native OS clipboard API or utility.
type SystemClipboard struct{}

// NewSystemClipboard returns a Clipboard backed by OS tools.
func NewSystemClipboard() Clipboard {
	return SystemClipboard{}
}

// Copy writes text into the system clipboard preserving UTF-8 characters.
func (SystemClipboard) Copy(ctx context.Context, text string) error {
	return copyToSystemClipboard(ctx, text)
}
