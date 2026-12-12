package chatbotgeneric

import "context"

type mimeTypeContextKey struct{}

// WithMimeType returns a copy of ctx carrying the mime type of the received message.
//
// The chatbot sets it to the Content-Type of the received message
// (as received, including parameters like charset). The mime type is passed
// by the context to keep the chatbotinterfaces.MessageHandler interface small.
func WithMimeType(ctx context.Context, mimeType string) context.Context {
	return context.WithValue(ctx, mimeTypeContextKey{}, mimeType)
}

// GetMimeType returns the mime type of the received message set by WithMimeType.
// It returns an empty string if no mime type is set.
func GetMimeType(ctx context.Context) string {
	ret, ok := ctx.Value(mimeTypeContextKey{}).(string)
	if !ok {
		return ""
	}

	return ret
}
