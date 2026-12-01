// Package heic decodes HEIC/HEIF pictures that Go's image packages cannot,
// with the platform's decoder: Android's ImageDecoder through a Kotlin
// native module. Where the module has no implementation, NewDecoder returns
// errors.ErrUnsupported and covers stay placeholders.
package heic

// Decoder decodes HEIC pictures to JPEG.
//
//mygo:native
type Decoder interface {
	// DecodeJPEG decodes data into a JPEG whose longest side is at most
	// maxSide pixels. It keeps the picture's orientation.
	DecodeJPEG(data []byte, maxSide int) ([]byte, error)
}
