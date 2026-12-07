package play

import (
	"testing"
)

var test_Instrumentalist = []*Instrumentalist{
	{
		MusicEngine: `fluidsynth`,
		SoundFonts:  []string{
			`../bins/SoundFont/MuseScore_General.sf3`,
			`../bins/SoundFont/MuseScore_General_copy.sf3`,
		},
		Hz:          44100,
		Volume:      0.6,
	},
}

func Test_Instrumentalist(t *testing.T) {
	for _, test := range test_Instrumentalist {
		err := test.Play(`./mu.mid`, `./mu.wav`)
		if err != nil {
			t.Fatalf("play failed: %v", err)
		}
	}
}
