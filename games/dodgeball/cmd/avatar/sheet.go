package main

import (
	"image"

	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art/sheet"
)

// Dodgeball's own poses and sheet layout. The shared layer draws a person
// standing and the head and shoulders, and a dog's side view; walking,
// being carried, curling into a ball and the cinematic dogs are this
// game's [spec Q15: a pose moves to the shared layer when a second game
// needs it].

// walkPoses are frames 0, 1, 2 of the cycle (played 0,1,2,1): two contact
// poses around the passing pose.
func walkPoses(v avatar.View) [sheet.WalkFrames]avatar.Pose {
	if v == avatar.ViewSide {
		return [3]avatar.Pose{
			{View: v, Bob: 1, Stride: 1},
			{View: v},
			{View: v, Bob: 1, Stride: -1},
		}
	}
	return [3]avatar.Pose{
		{View: v, Bob: 1, LiftR: 2, ArmL: 2, ArmR: -2},
		{View: v},
		{View: v, Bob: 1, LiftL: 2, ArmL: -2, ArmR: 2},
	}
}

// charSheet renders a character's sheet in the internal/art/sheet layout.
func charSheet(a avatar.Avatar) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, sheet.CharSheetW, sheet.CharSheetH))
	put := func(r image.Rectangle, img *image.RGBA, flip bool) {
		if flip {
			img = avatar.FlipH(img)
		}
		avatar.Blit(out, img, r.Min.X, r.Min.Y)
	}
	for _, d := range avatar.Dirs {
		put(sheet.Idle(int(d)), a.Idle(d), false)
		v, flip := d.View()
		for i, p := range walkPoses(v) {
			put(sheet.Walk(int(d), i), a.Frame(p), flip)
		}
	}
	carried := a.Frame(avatar.Pose{View: avatar.ViewFront, Limp: true, ArmL: 2, ArmR: 2, HeadDY: 1, Eyes: avatar.EyesClosed})
	put(sheet.Carried(), carried, false)
	put(sheet.Ball(), ballOf(a), false)
	put(sheet.Portrait(), a.Portrait(), false)
	return out
}

// heroStyles are the dogs' personalities in the cinematic, in avatar.Dogs
// order.
var heroStyles = [2]heroStyle{
	// dog1 (boss, sits on the left): head cocked towards dog2, ponytail
	// flopping over, apricot tear stains and a big tongue.
	{Tie: heroTieBlue, Tilt: 7, Topknot: topknotPony, Tongue: 2, Blush: true},
	// dog2 (banwan, sits on the right): leans towards dog1, a palm-tree
	// topknot and a plumed tail.
	{Tie: heroTieRed, Tilt: -6, Topknot: topknotPalm, Tail: true, Tongue: 1, EarDrop: 6, Socks: true},
}

// dogSheet renders a dog in the internal/art/sheet layout.
func dogSheet(d avatar.DogLook, s heroStyle) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, sheet.DogSheetW, sheet.DogSheetH))
	for i, g := range avatar.RunCycle {
		r := sheet.DogRun(i)
		avatar.Blit(out, d.Frame(g, false), r.Min.X, r.Min.Y)
		r = sheet.DogCarry(i)
		avatar.Blit(out, d.Frame(g, true), r.Min.X, r.Min.Y)
	}
	r := sheet.DogHero()
	avatar.Blit(out, hero(s), r.Min.X, r.Min.Y)
	return out
}
