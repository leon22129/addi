package TOOLS

import (
	"bytes"
	"encoding/binary"
	"math"
)

type Amplitude struct {
	closing chan struct{}
	level   chan<- float64

	haverun bool
}

const (
	MIN_MAX_VOL = 0.1

	SMOOTHING_FAST = 0.9
	SMOOTHING_SLOW = 0.99
)

var (
	vol           = float64(0)
	volMax        = MIN_MAX_VOL
	MAX_SMOOTHING = math.Pow(0.999, 1.0/100)

	firstRun = true
)

// taken from:
// https://github.com/processing/p5.js/blob/master/lib/addons/p5.sound.js#L2305
func (a *Amplitude) amp(slice []int32) float64 {
	bufLength := float64(len(slice))

	sum := float64(0)
	for _, n := range slice {
		x := math.Abs(float64(n) / math.MaxInt16)
		sum += math.Pow(math.Min(float64(x)/volMax, 1), 2)
	}
	rms := math.Sqrt(sum / bufLength)

	if !a.haverun && rms > 0 {
		volMax = rms
		a.haverun = true
	}

	if rms > volMax {
		volMax = (1-SMOOTHING_FAST)*rms + volMax*SMOOTHING_FAST
	} else {
		volMax = (1-SMOOTHING_SLOW)*rms + volMax*SMOOTHING_SLOW
	}

	return volMax
}

func InitAmplitude(level chan<- float64) *Amplitude {
	return &Amplitude{
		closing: make(chan struct{}),
		level:   level,
	}
}

func (a *Amplitude) RunByteArray(byteSlice []byte) float64 {
	int32Slice := make([]int32, 0, len(byteSlice)/2)

	reader := bytes.NewReader(byteSlice)
	for reader.Len() >= 2 {
		var value int16
		if err := binary.Read(reader, binary.LittleEndian, &value); err != nil {
			panic(err)
		}
		int32Slice = append(int32Slice, int32(value))
	}

	val := a.amp(int32Slice)
	val = val * 1250
	return val
}

func (a *Amplitude) Close() {
	close(a.closing)
}
