// Package chatbotmessagehandleroptions contains the options of the handlers
// provided by chatbotmessagehandler.
package chatbotmessagehandleroptions

import "time"

// NewTimeHandlerOptions are the options for chatbotmessagehandler.NewTimeHandler.
// All fields are optional. The getters are safe to call on a nil receiver.
type NewTimeHandlerOptions struct {
	// Location is the time zone used in the response. Default is time.Local.
	Location *time.Location

	// Now is the time source. Default is time.Now.
	// It is mainly used to make the handler testable.
	Now func() time.Time
}

// GetLocation returns the configured location or time.Local if none is set.
func (o *NewTimeHandlerOptions) GetLocation() *time.Location {
	if o == nil || o.Location == nil {
		return time.Local
	}

	return o.Location
}

// GetNow returns the configured time source or time.Now if none is set.
func (o *NewTimeHandlerOptions) GetNow() func() time.Time {
	if o == nil || o.Now == nil {
		return time.Now
	}

	return o.Now
}
