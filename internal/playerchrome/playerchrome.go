// Package playerchrome paints the Android window behind the player, where
// the display cutout and the system's bars leave room around the picture.
package playerchrome

// Window controls the window around the player: a black backdrop under the
// cutout, and room for the picture to draw into it.
//
//mygo:native
type Window interface {
	// Enter turns the window black and lets the picture draw into the
	// display's cutout.
	Enter() error
	// Leave restores the window for the pages around the player.
	Leave() error
}
