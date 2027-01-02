package qrcodeutils

// Contact contains the data of a contact card used for vCard and MeCard QR codes.
//
// At least FirstName or LastName must be set. All other fields are optional.
type Contact struct {
	FirstName    string
	LastName     string
	Organization string

	// Title is only used by vCard. MeCard has no title field.
	Title string

	Phone string
	Email string

	// Url is parsed using urlsutils. A missing scheme defaults to 'https'.
	Url string

	// Address is the whole address as one line.
	Address string

	Note string
}
