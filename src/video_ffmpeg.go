package main

// Video support removed: same API, no FFmpeg.
type bgVideo struct {
	texture   Texture
	scaleMode BgVideoScaleMode
	muted     bool
}

func (bgv *bgVideo) Open(filename string, volume int, sm BgVideoScaleMode, sf BgVideoScaleFilter, loop bool) error {
	return nil // the background just stays empty
}

func (bgv *bgVideo) Tick() error            { return nil }
func (bgv *bgVideo) SetSpeed(speed float64) {}
func (bgv *bgVideo) SetPlaying(on bool)     {}
func (bgv *bgVideo) SetVisible(on bool)     {}
func (bgv *bgVideo) Reset()                 {}
func (bgv *bgVideo) updateAudioVolume()     {}
func (bgv *bgVideo) MixerCleared()          {}
func (bgv *bgVideo) Close()                 {}
