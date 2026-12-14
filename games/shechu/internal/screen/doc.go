// Package screen is 社畜亂打's screen in the framework: a
// shell.RealtimeView that reads the keys, feeds pictures to the view model
// and draws the 3D pass and the HUD (architecture 2.11, 6.1).
//
// New must return quickly and touch no GPU (on the host it runs inside the
// party app's frame before the host listens), so generation runs in the
// background from scene3d.Prepare and uploads happen a slice at a time in
// Draw. An app run that never plays 社畜亂打 pays nothing for it.
package screen
