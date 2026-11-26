package main

// Sanftes Glockenläuten für das Ende des Timers – wird im Programm erzeugt, keine Sounddatei nötig.

import (
	"encoding/binary"
	"math"
)

// BellWAV erzeugt drei weich ausklingende Glockenschläge (G – E – C) als WAV, 44,1 kHz, 16 Bit, mono.
func BellWAV() []byte {
	const rate = 44100
	strikes := []struct{ t, f, amp float64 }{
		{0, 783.99, 1}, {0.9, 659.25, 0.9}, {1.8, 523.25, 0.85},
	}
	// Teiltöne einer Glocke: Verhältnis, Lautstärke, Abklingzeit (s)
	partials := []struct{ ratio, amp, decay float64 }{
		{1, 1, 1.8}, {2, 0.4, 1.1}, {3.01, 0.18, 0.7}, {4.2, 0.09, 0.45}, {5.43, 0.04, 0.3},
	}
	const dur = 5.0
	n := int(dur * rate)
	buf := make([]float64, n)
	for _, s := range strikes {
		start := int(s.t * rate)
		for i := start; i < n; i++ {
			t := float64(i-start) / rate
			env := 1.0
			if t < 0.006 { // weicher Anschlag ohne Knacken
				env = t / 0.006
			}
			v := 0.0
			for _, p := range partials {
				v += p.amp * math.Exp(-t/p.decay) * math.Sin(2*math.Pi*s.f*p.ratio*t)
			}
			buf[i] += s.amp * env * v
		}
	}
	fade := int(0.4 * rate)
	for i := n - fade; i < n; i++ {
		buf[i] *= float64(n-i) / float64(fade)
	}
	peak := 0.0
	for _, v := range buf {
		peak = math.Max(peak, math.Abs(v))
	}
	scale := 0.45 * 32767 / peak

	data := make([]byte, 44+2*n)
	copy(data[0:], "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(36+2*n))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1) // PCM
	binary.LittleEndian.PutUint16(data[22:], 1) // mono
	binary.LittleEndian.PutUint32(data[24:], rate)
	binary.LittleEndian.PutUint32(data[28:], rate*2)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], uint32(2*n))
	for i, v := range buf {
		binary.LittleEndian.PutUint16(data[44+2*i:], uint16(int16(v*scale)))
	}
	return data
}
