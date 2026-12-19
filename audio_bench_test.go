package main

import (
	"io"
	"math"
	"math/cmplx"
	"runtime"
	"testing"
	"time"
)

const benchFrames = 1024 // 1024 stereo frames @ 48 kHz ≈ 21.333 ms real-time audio

// spectralMetrics summarizes broadband RMS, peak, stereo width, and spectral band energy
// computed with 1024-point Hann-windowed radix-2 FFT frames.
type spectralMetrics struct {
	rms         float64
	peak        float64
	stereoDiff  float64
	lowEnergy   float64 // 60 - 500 Hz
	midEnergy   float64 // 500 - 1200 Hz
	readBand    float64 // 1200 - 3500 Hz (inner-voice subvocalization sensitive band)
	highEnergy  float64 // 1200 - 8000 Hz
	highRatio   float64 // highEnergy / (lowEnergy + midEnergy + highEnergy)
	readRatio   float64 // readBand / (lowEnergy + midEnergy + highEnergy)
	centroidHz  float64
	maxStepDiff float64
}

func analyzeStereoBuffer(t *testing.T, buf []float32) spectralMetrics {
	t.Helper()
	frames := len(buf) / 2
	var sumSq, sumDiffSq, peak, maxDiff float64
	var prevL, prevR float64
	for i := range frames {
		l := float64(buf[i*2])
		r := float64(buf[i*2+1])
		if math.IsNaN(l) || math.IsInf(l, 0) || math.IsNaN(r) || math.IsInf(r, 0) {
			t.Fatalf("non-finite sample at frame %d: L=%v R=%v", i, l, r)
		}
		if a := math.Abs(l); a > peak {
			peak = a
		}
		if a := math.Abs(r); a > peak {
			peak = a
		}
		if i > 0 {
			if d := math.Abs(l - prevL); d > maxDiff {
				maxDiff = d
			}
			if d := math.Abs(r - prevR); d > maxDiff {
				maxDiff = d
			}
		}
		prevL, prevR = l, r
		sumSq += 0.5 * (l*l + r*r)
		diff := l - r
		sumDiffSq += diff * diff
	}

	const fftN = 1024
	const hop = 512
	var win [fftN]float64
	for i := range fftN {
		win[i] = 0.5 * (1.0 - math.Cos(2.0*math.Pi*float64(i)/float64(fftN-1)))
	}
	binHz := float64(synthRate) / float64(fftN)

	var x [fftN]complex128
	var lowE, midE, readE, highE, weightedFreq, totalMag float64
	numHops := 0
	for start := 0; start+fftN <= frames; start += hop {
		for k := range fftN {
			mono := 0.5 * (float64(buf[(start+k)*2]) + float64(buf[(start+k)*2+1]))
			x[k] = complex(mono*win[k], 0)
		}
		fftRadix2(x[:])
		for k := 1; k < fftN/2; k++ {
			hz := float64(k) * binHz
			mag := cmplx.Abs(x[k])
			p := mag * mag
			if hz >= 60 && hz < 500 {
				lowE += p
			} else if hz >= 500 && hz < 1200 {
				midE += p
			}
			if hz >= 1200 && hz <= 3500 {
				readE += p
			}
			if hz >= 1200 && hz <= 8000 {
				highE += p
			}
			if hz >= 40 && hz <= 12000 {
				weightedFreq += hz * p
				totalMag += p
			}
		}
		numHops++
	}
	if numHops > 0 {
		inv := 1.0 / float64(numHops)
		lowE *= inv
		midE *= inv
		readE *= inv
		highE *= inv
	}
	denom := lowE + midE + highE
	var highRatio, readRatio, centroid float64
	if denom > 0 {
		highRatio = highE / denom
		readRatio = readE / denom
	}
	if totalMag > 0 {
		centroid = weightedFreq / totalMag
	}

	return spectralMetrics{
		rms:         math.Sqrt(sumSq / float64(frames)),
		peak:        peak,
		stereoDiff:  math.Sqrt(sumDiffSq / float64(frames)),
		lowEnergy:   lowE,
		midEnergy:   midE,
		readBand:    readE,
		highEnergy:  highE,
		highRatio:   highRatio,
		readRatio:   readRatio,
		centroidHz:  centroid,
		maxStepDiff: maxDiff,
	}
}

func TestAudioSoundscapesAcousticQuality(t *testing.T) {
	const renderSec = 3
	buf := make([]float32, synthRate*renderSec*2)
	metrics := make([]spectralMetrics, len(soundscapes))

	for idx, sc := range soundscapes {
		synth := newEndlessSoundscape(idx, sc.baseDensity, sc.baseWarmth, sc.basePulse)
		bed := newAmbientBedSynth(bedOff, 0, 0.5)
		bus := newMixerBusDecoder(synth, bed, modeSoundscape)

		n, err := bus.Read(buf)
		if err != nil {
			t.Fatalf("scene %s read error: %v", sc.id, err)
		}
		if n != len(buf) {
			t.Fatalf("scene %s short read: got %d want %d", sc.id, n, len(buf))
		}

		m := analyzeStereoBuffer(t, buf)
		metrics[idx] = m
		t.Logf("scene %-12s | rms=%.4f peak=%.4f stereoDiff=%.4f centroid=%6.1fHz readBand=%.5f highRatio=%.5f",
			sc.id, m.rms, m.peak, m.stereoDiff, m.centroidHz, m.readBand, m.highRatio)

		if m.peak > 0.99 {
			t.Errorf("scene %s clipped: peak=%.4f > 0.99", sc.id, m.peak)
		}
		if m.rms < 0.025 || m.rms > 0.30 {
			t.Errorf("scene %s RMS out of comfortable listening window [0.025, 0.30]: %.4f", sc.id, m.rms)
		}
		if m.stereoDiff < 0.005 {
			t.Errorf("scene %s lacks stereo spatiality: stereoDiff=%.5f", sc.id, m.stereoDiff)
		}
	}

	// Verify distinct psychoacoustic spectral identities across scenes:
	// idx: 0=focus, 1=deep_work, 2=light_flow, 3=calm_reading, 4=reset
	focus := metrics[0]
	deepWork := metrics[1]
	lightFlow := metrics[2]
	calmRead := metrics[3]

	// Calm Reading deliberately carves out the 1.2-3.5 kHz subvocalization band & rolls off highs.
	if !(calmRead.highEnergy < lightFlow.highEnergy*0.25) {
		t.Errorf("expected Calm Reading high-freq energy (%.6f) << Light Flow (%.6f)",
			calmRead.highEnergy, lightFlow.highEnergy)
	}
	if !(calmRead.readBand < lightFlow.readBand*0.25) {
		t.Errorf("expected Calm Reading 1.2-3.5kHz energy (%.6f) << Light Flow (%.6f)",
			calmRead.readBand, lightFlow.readBand)
	}
	if !(calmRead.centroidHz < lightFlow.centroidHz-40.0) {
		t.Errorf("expected Calm Reading centroid (%.1f Hz) distinctly darker than Light Flow (%.1f Hz)",
			calmRead.centroidHz, lightFlow.centroidHz)
	}
	if !(deepWork.highRatio < lightFlow.highRatio) {
		t.Errorf("expected Deep Work highRatio (%.6f) darker than Light Flow (%.6f)",
			deepWork.highRatio, lightFlow.highRatio)
	}
	if !(calmRead.highRatio < focus.highRatio) {
		t.Errorf("expected Calm Reading highRatio (%.6f) darker than Focus (%.6f)",
			calmRead.highRatio, focus.highRatio)
	}

	// Verify Reset mode responds smoothly to SetBreathEnvelope (inhale vs exhale swell).
	resetSynth := newEndlessSoundscape(4, soundscapes[4].baseDensity, soundscapes[4].baseWarmth, soundscapes[4].basePulse)
	resetBuf := make([]float32, synthRate*2) // 1s
	resetSynth.SetBreathEnvelope(0.05)
	resetSynth.renderBlockStereo(resetBuf) // settle exhale
	resetSynth.renderBlockStereo(resetBuf)
	exhaleM := analyzeStereoBuffer(t, resetBuf)

	resetSynth.SetBreathEnvelope(0.95)
	resetSynth.renderBlockStereo(resetBuf) // settle inhale
	resetSynth.renderBlockStereo(resetBuf)
	inhaleM := analyzeStereoBuffer(t, resetBuf)
	t.Logf("reset breath     | exhale rms=%.4f centroid=%.1fHz -> inhale rms=%.4f centroid=%.1fHz",
		exhaleM.rms, exhaleM.centroidHz, inhaleM.rms, inhaleM.centroidHz)
	if !(inhaleM.rms > exhaleM.rms*1.35) {
		t.Errorf("expected Reset inhale RMS (%.4f) significantly fuller than exhale (%.4f)", inhaleM.rms, exhaleM.rms)
	}
	if !(inhaleM.centroidHz > exhaleM.centroidHz+8.0) {
		t.Errorf("expected Reset inhale centroid (%.1f Hz) brighter than exhale (%.1f Hz)", inhaleM.centroidHz, exhaleM.centroidHz)
	}
}

func TestAudioWoodenReverbTailAndInstruments(t *testing.T) {
	// 1. Direct wooden reverb impulse response check: non-zero stereo-decorrelated tail with clean decay.
	rv := warmWoodReverb{denorm: 1e-18}
	const tailFrames = synthRate * 2 // 2 seconds
	var earlySq, midSq, lateSq, diffSq float64
	for i := range tailFrames {
		var inL, inR float64
		if i < 64 {
			// Short warm woody impulse burst
			inL = 0.6 * math.Sin(2*math.Pi*440*float64(i)/synthRate)
			inR = 0.5 * math.Sin(2*math.Pi*440*float64(i)/synthRate+0.3)
		}
		wL, wR := rv.process(inL, inR, 0.88, 0.36)
		if math.IsNaN(wL) || math.IsInf(wL, 0) || math.IsNaN(wR) || math.IsInf(wR, 0) {
			t.Fatalf("reverb produced non-finite value at frame %d", i)
		}
		if math.Abs(wL) > 1.0 || math.Abs(wR) > 1.0 {
			t.Fatalf("reverb exploded at frame %d: L=%.4f R=%.4f", i, wL, wR)
		}
		e := 0.5 * (wL*wL + wR*wR)
		switch {
		case i >= 1200 && i < 12000: // 25ms - 250ms early bloom
			earlySq += e
			diffSq += (wL - wR) * (wL - wR)
		case i >= 24000 && i < 48000: // 0.5s - 1.0s mid decay
			midSq += e
		case i >= 72000 && i < 96000: // 1.5s - 2.0s late decay
			lateSq += e
		}
	}
	earlyRMS := math.Sqrt(earlySq / 10800.0)
	midRMS := math.Sqrt(midSq / 24000.0)
	lateRMS := math.Sqrt(lateSq / 24000.0)
	stereoDiff := math.Sqrt(diffSq / 10800.0)
	t.Logf("wooden reverb IR | earlyRMS=%.5f midRMS=%.5f lateRMS=%.6f stereoDiff=%.5f",
		earlyRMS, midRMS, lateRMS, stereoDiff)

	if earlyRMS < 0.005 {
		t.Fatalf("wooden reverb early bloom too weak: %.6f", earlyRMS)
	}
	if !(earlyRMS > midRMS && midRMS > lateRMS) {
		t.Fatalf("wooden reverb tail must decay monotonically: early=%.5f mid=%.5f late=%.6f",
			earlyRMS, midRMS, lateRMS)
	}
	if stereoDiff < 0.002 {
		t.Fatalf("wooden reverb lacks stereo diffusion: stereoDiff=%.6f", stereoDiff)
	}

	// 2. Verify singing bowl chime blooms cleanly with zero clipping.
	s := newEndlessSoundscape(0, 0.0, 0.45, 0.0)
	s.TriggerChime()
	buf := make([]float32, synthRate*2*2) // 2s stereo
	s.renderBlockStereo(buf)
	m := analyzeStereoBuffer(t, buf)
	if m.peak > 0.99 || m.rms < 0.03 {
		t.Fatalf("singing bowl chime unexpected level: rms=%.4f peak=%.4f", m.rms, m.peak)
	}
}

func TestAudioAmbientBedsStereoAndDualLayer(t *testing.T) {
	const frames = synthRate * 2 // 2 seconds stereo
	buf := make([]float32, frames*2)

	// 1. bedOff must produce exact silence.
	offBed := newAmbientBedSynth(bedOff, 0.8, 0.5)
	offBed.renderBlockStereo(buf)
	for i, v := range buf {
		if v != 0 {
			t.Fatalf("expected silence for bedOff, got %.6f at %d", v, i)
		}
	}

	// 2. All 6 active ambient beds must be finite, non-clipping, audible, and stereo-decorrelated (L != R).
	for _, k := range allBedKinds {
		if k == bedOff {
			continue
		}
		bed := newAmbientBedSynth(k, 0.72, 0.45)
		bed.renderBlockStereo(buf)

		var sumL, sumR, sumLL, sumRR, sumLR, sumDiffSq, peak float64
		for i := range frames {
			l := float64(buf[i*2])
			r := float64(buf[i*2+1])
			if math.IsNaN(l) || math.IsInf(l, 0) || math.IsNaN(r) || math.IsInf(r, 0) {
				t.Fatalf("bed %s non-finite sample at %d", k, i)
			}
			if a := math.Abs(l); a > peak {
				peak = a
			}
			if a := math.Abs(r); a > peak {
				peak = a
			}
			sumL += l
			sumR += r
			sumLL += l * l
			sumRR += r * r
			sumLR += l * r
			d := l - r
			sumDiffSq += d * d
		}
		n := float64(frames)
		meanL, meanR := sumL/n, sumR/n
		varL := sumLL/n - meanL*meanL
		varR := sumRR/n - meanR*meanR
		covLR := sumLR/n - meanL*meanR
		corr := covLR / math.Sqrt(max(varL*varR, 1e-18))
		rms := math.Sqrt(0.5 * (sumLL + sumRR) / n)
		diffRMS := math.Sqrt(sumDiffSq / n)

		t.Logf("bed %-8s     | rms=%.4f peak=%.4f corrLR=%+.4f diffRMS=%.4f", k, rms, peak, corr, diffRMS)
		if peak > 0.99 {
			t.Errorf("bed %s clipped: peak=%.4f", k, peak)
		}
		if rms < 0.008 {
			t.Errorf("bed %s too quiet: rms=%.5f", k, rms)
		}
		if math.Abs(corr) > 0.35 {
			t.Errorf("bed %s L/R correlation too high (insufficient stereo decorrelation): corr=%.4f", k, corr)
		}
		if diffRMS < rms*0.50 {
			t.Errorf("bed %s L/R difference energy too low: diffRMS=%.4f rms=%.4f", k, diffRMS, rms)
		}
	}

	// 3. Dual-layer mixing stress test at high levels + active soundscape on mixerBus must never clip.
	dualPairs := [][2]bedKind{
		{bedRain, bedEmber},
		{bedWind, bedStream},
		{bedPink, bedBrown},
	}
	for _, pair := range dualPairs {
		bed := newAmbientBedSynth(pair[0], 0.90, 0.35)
		bed.ConfigureSecondary(pair[1], 0.90)
		bed.renderBlockStereo(buf)
		m := analyzeStereoBuffer(t, buf)
		if m.peak > 0.99 {
			t.Errorf("dual bed %s+%s clipped: peak=%.4f", pair[0], pair[1], m.peak)
		}

		// Also mix with active soundscape through master mixerBusDecoder.
		synth := newEndlessSoundscape(2, 0.85, 0.30, 0.85)
		bus := newMixerBusDecoder(synth, bed, modeSoundscape)
		if _, err := bus.Read(buf); err != nil {
			t.Fatalf("mixerBus read failed for %s+%s: %v", pair[0], pair[1], err)
		}
		bm := analyzeStereoBuffer(t, buf)
		if bm.peak > 0.99 {
			t.Errorf("mixerBus with %s+%s clipped: peak=%.4f", pair[0], pair[1], bm.peak)
		}
	}
}

func TestAudioSceneSwitchClickFree(t *testing.T) {
	sc0 := soundscapes[0]
	synth := newEndlessSoundscape(0, sc0.baseDensity, sc0.baseWarmth, sc0.basePulse)
	bed := newAmbientBedSynth(bedOff, 0, 0.5)
	bus := newMixerBusDecoder(synth, bed, modeSoundscape)

	// Transition sequence covering every scene including Reset and rapid mid-fade switching.
	switches := []struct {
		target int
		frames int // frames rendered after switch before next switch
	}{
		{0, synthRate / 2},  // 0.5s steady Focus
		{1, synthRate / 2},  // Focus -> Deep Work
		{2, synthRate / 2},  // Deep Work -> Light Flow
		{3, synthRate / 2},  // Light Flow -> Calm Reading
		{4, synthRate / 2},  // Calm Reading -> Reset
		{0, synthRate / 2},  // Reset -> Focus
		{2, synthRate / 20}, // Rapid switch (50ms later, mid-crossfade!)
		{3, synthRate / 20}, // Rapid switch again (50ms later!)
		{1, synthRate / 2},  // Settle in Deep Work
	}

	var prevL, prevR float64
	hasPrev := false
	maxBoundaryDelta := 0.0
	maxOverallDelta := 0.0

	for stepIdx, sw := range switches {
		if stepIdx > 0 {
			sc := soundscapes[sw.target]
			synth.SetScene(sw.target)
			synth.SetSculpt(sc.baseDensity, sc.baseWarmth, sc.basePulse)
		}
		buf := make([]float32, sw.frames*2)
		if _, err := bus.Read(buf); err != nil {
			t.Fatalf("step %d read failed: %v", stepIdx, err)
		}
		for i := range sw.frames {
			l := float64(buf[i*2])
			r := float64(buf[i*2+1])
			if math.IsNaN(l) || math.IsInf(l, 0) || math.IsNaN(r) || math.IsInf(r, 0) {
				t.Fatalf("non-finite sample at step %d frame %d", stepIdx, i)
			}
			if math.Abs(l) > 0.99 || math.Abs(r) > 0.99 {
				t.Fatalf("clipping during scene switch at step %d frame %d: L=%.4f R=%.4f", stepIdx, i, l, r)
			}
			if hasPrev {
				dl := math.Abs(l - prevL)
				dr := math.Abs(r - prevR)
				d := max(dl, dr)
				if d > maxOverallDelta {
					maxOverallDelta = d
				}
				// Check the exact switch boundary window (first 64 frames right after SetScene).
				if stepIdx > 0 && i < 64 && d > maxBoundaryDelta {
					maxBoundaryDelta = d
				}
			}
			prevL, prevR = l, r
			hasPrev = true
		}
	}

	t.Logf("scene switch continuity | maxBoundaryDelta=%.5f maxOverallDelta=%.5f",
		maxBoundaryDelta, maxOverallDelta)
	if maxBoundaryDelta > 0.035 {
		t.Errorf("audible pop/click detected on SetScene boundary: maxBoundaryDelta=%.5f > 0.035", maxBoundaryDelta)
	}
	if maxOverallDelta > 0.06 {
		t.Errorf("excessive sample jump across scene switches: maxOverallDelta=%.5f > 0.06", maxOverallDelta)
	}
}

// waitForAllocQuiescence waits briefly for any ambient runtime/GPU background
// goroutine to stop allocating so testing.AllocsPerRun measures only the DSP
// hot path deterministically on slower CI VMs without relaxing the == 0 check.
func waitForAllocQuiescence() {
	deadline := time.Now().Add(2 * time.Second)
	var m1, m2 runtime.MemStats
	for time.Now().Before(deadline) {
		runtime.GC()
		runtime.ReadMemStats(&m1)
		time.Sleep(15 * time.Millisecond)
		runtime.ReadMemStats(&m2)
		if m2.Mallocs == m1.Mallocs {
			return
		}
	}
}

func TestAudioZeroAllocHotPath(t *testing.T) {
	sc := soundscapes[0]
	synth := newEndlessSoundscape(0, sc.baseDensity, sc.baseWarmth, sc.basePulse)
	bed := newAmbientBedSynth(bedRain, 0.30, 0.55)
	bed.ConfigureSecondary(bedEmber, 0.22)
	bus := newMixerBusDecoder(synth, bed, modeSoundscape)
	buf := make([]float32, benchFrames*2)

	// Warm up voices, reverb, and bed states.
	for range 40 {
		_, _ = bus.Read(buf)
	}
	waitForAllocQuiescence()

	allocsSoundscape := testing.AllocsPerRun(50, func() {
		synth.renderBlockStereo(buf)
	})
	allocsBed := testing.AllocsPerRun(50, func() {
		bed.renderBlockStereo(buf)
	})
	allocsBus := testing.AllocsPerRun(50, func() {
		_, _ = bus.Read(buf)
	})

	t.Logf("hot-path allocs/block | soundscape=%.1f bed=%.1f mixerBus=%.1f",
		allocsSoundscape, allocsBed, allocsBus)
	if allocsSoundscape > 0 {
		t.Errorf("expected 0 allocs in endlessSoundscape hot path, got %.1f", allocsSoundscape)
	}
	if allocsBed > 0 {
		t.Errorf("expected 0 allocs in ambientBedSynth hot path, got %.1f", allocsBed)
	}
	if allocsBus > 0 {
		t.Errorf("expected 0 allocs in mixerBusDecoder.Read hot path, got %.1f", allocsBus)
	}
}

func BenchmarkEndlessSoundscapeBlock(b *testing.B) {
	sc := soundscapes[0]
	synth := newEndlessSoundscape(0, 0.65, sc.baseWarmth, sc.basePulse)
	buf := make([]float32, benchFrames*2)

	// Warm up so multiple felt piano, singing bowl, and sub-bass voices + wooden reverb are active.
	for range 60 {
		synth.renderBlockStereo(buf)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		synth.renderBlockStereo(buf)
	}
	b.StopTimer()
	nsPerBlock := float64(b.Elapsed().Nanoseconds()) / float64(b.N)
	rtBudgetNs := float64(benchFrames) / float64(synthRate) * 1e9 // 21.333 ms
	b.ReportMetric(nsPerBlock/rtBudgetNs*100.0, "cpu%")
}

func BenchmarkAmbientBedDualLayer(b *testing.B) {
	// Benchmark two complex physical beds simultaneously: Rain + Ember (and Wind + Stream cost is comparable).
	bed := newAmbientBedSynth(bedRain, 0.35, 0.55)
	bed.ConfigureSecondary(bedEmber, 0.28)
	buf := make([]float32, benchFrames*2)

	for range 30 {
		bed.renderBlockStereo(buf)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		bed.renderBlockStereo(buf)
	}
	b.StopTimer()
	nsPerBlock := float64(b.Elapsed().Nanoseconds()) / float64(b.N)
	rtBudgetNs := float64(benchFrames) / float64(synthRate) * 1e9
	b.ReportMetric(nsPerBlock/rtBudgetNs*100.0, "cpu%")
}

func BenchmarkMixerBusRead48k(b *testing.B) {
	sc := soundscapes[0]
	synth := newEndlessSoundscape(0, 0.65, sc.baseWarmth, sc.basePulse)
	bed := newAmbientBedSynth(bedWind, 0.30, 0.55)
	bed.ConfigureSecondary(bedStream, 0.25)
	bus := newMixerBusDecoder(synth, bed, modeSoundscape)
	buf := make([]float32, benchFrames*2)

	for range 60 {
		_, _ = bus.Read(buf)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = bus.Read(buf)
	}
	b.StopTimer()
	nsPerBlock := float64(b.Elapsed().Nanoseconds()) / float64(b.N)
	rtBudgetNs := float64(benchFrames) / float64(synthRate) * 1e9
	b.ReportMetric(nsPerBlock/rtBudgetNs*100.0, "cpu%")
}

// sineTestDecoder is a deterministic multi-rate stereo PCM decoder for verifying
// M4 phase-continuous resampling, duration accuracy, and 96 kHz anti-aliasing.
type sineTestDecoder struct {
	rate        int
	ch          int
	totalFrames int64
	pos         int64
	freqHz      float64
	amp         float64
}

func (d *sineTestDecoder) SampleRate() int { return d.rate }
func (d *sineTestDecoder) Channels() int   { return d.ch }
func (d *sineTestDecoder) Len() int64      { return d.totalFrames }
func (d *sineTestDecoder) SetPosition(frame int64) error {
	if frame < 0 {
		frame = 0
	}
	if frame > d.totalFrames {
		frame = d.totalFrames
	}
	d.pos = frame
	return nil
}
func (d *sineTestDecoder) Read(buf []float32) (int, error) {
	if d.pos >= d.totalFrames {
		return 0, io.EOF
	}
	maxFrames := len(buf) / d.ch
	rem := int(d.totalFrames - d.pos)
	nFrames := min(maxFrames, rem)
	for i := range nFrames {
		t := float64(d.pos+int64(i)) / float64(d.rate)
		v := float32(d.amp * math.Sin(2*math.Pi*d.freqHz*t))
		if d.ch == 1 {
			buf[i] = v
		} else {
			buf[i*2] = v
			buf[i*2+1] = v
		}
	}
	d.pos += int64(nFrames)
	if d.pos >= d.totalFrames {
		return nFrames * d.ch, io.EOF
	}
	return nFrames * d.ch, nil
}

func TestAudioResamplerRatesAccuracyAndAntiAliasing(t *testing.T) {
	// 1. Duration accuracy and cross-buffer phase continuity across 44.1 / 48 / 96 kHz.
	for _, rate := range []int{44100, 48000, 96000} {
		const durSec = 2.0
		dec := &sineTestDecoder{
			rate:        rate,
			ch:          2,
			totalFrames: int64(float64(rate) * durSec),
			freqHz:      440,
			amp:         0.5,
		}
		rt := newResampledTrack(dec, nil, 0, false)
		var out []float64
		var maxStep float64
		prev := 0.0
		for {
			l, r, ok, err := rt.readFrame()
			if err != nil {
				t.Fatalf("rate %d unexpected decode error: %v", rate, err)
			}
			if !ok {
				break
			}
			if math.IsNaN(l) || math.IsInf(l, 0) || math.IsNaN(r) || math.IsInf(r, 0) {
				t.Fatalf("rate %d emitted non-finite sample", rate)
			}
			if len(out) > 2000 { // after 33ms fade-in
				if d := math.Abs(l - prev); d > maxStep {
					maxStep = d
				}
			}
			prev = l
			out = append(out, l)
		}
		rt.close()

		expectedOut := int(durSec * synthRate)
		errRatio := math.Abs(float64(len(out)-expectedOut)) / float64(expectedOut)
		if errRatio > 0.002 {
			t.Fatalf("rate %d duration error too large: got %d frames, want ~%d (err=%.4f%%)",
				rate, len(out), expectedOut, errRatio*100)
		}
		// 440 Hz @ 48 kHz with amp=0.5 has max theoretical per-sample slope = 0.5 * 2*pi*440/48000 = 0.0288.
		// Any refill discontinuity or dropped fractional sample causes a sudden jump >> 0.06.
		if maxStep > 0.05 {
			t.Fatalf("rate %d resampler discontinuity detected across refills: maxStep=%.5f", rate, maxStep)
		}
	}

	// 2. Anti-aliasing check: 96 kHz input with 32 kHz tone (above 48 kHz Nyquist of 24 kHz)
	// must be strongly attenuated compared to a 1 kHz in-band tone.
	measureRMS := func(freqHz float64) float64 {
		dec := &sineTestDecoder{rate: 96000, ch: 2, totalFrames: 96000, freqHz: freqHz, amp: 0.6}
		rt := newResampledTrack(dec, nil, 0, false)
		defer rt.close()
		var sumSq float64
		var count int
		for i := 0; i < synthRate; i++ {
			l, _, ok, err := rt.readFrame()
			if err != nil {
				t.Fatalf("96kHz anti-alias read err: %v", err)
			}
			if !ok {
				break
			}
			if i >= 4800 { // skip fade-in & filter transient
				sumSq += l * l
				count++
			}
		}
		return math.Sqrt(sumSq / float64(max(count, 1)))
	}
	inBandRMS := measureRMS(1000)
	aliasRMS := measureRMS(32000)
	t.Logf("96kHz->48kHz anti-aliasing | 1kHz RMS=%.4f, 32kHz alias RMS=%.4f (atten=%.1f dB)",
		inBandRMS, aliasRMS, 20*math.Log10(max(aliasRMS, 1e-9)/max(inBandRMS, 1e-9)))
	if !(aliasRMS < inBandRMS*0.35) {
		t.Fatalf("expected 32 kHz ultrasonic tone attenuated during 96->48 kHz downsampling: 1k=%.4f 32k=%.4f",
			inBandRMS, aliasRMS)
	}
}
