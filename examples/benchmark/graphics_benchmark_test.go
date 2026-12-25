package main

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestBenchmarkApp_InitVulkan(t *testing.T) {
	app := &BenchmarkApp{
		startTime:     time.Now(),
		lastFrameTime: time.Now(),
	}

	// Test Vulkan initialization (should fail gracefully without drivers)
	err := app.initVulkan()
	if err != nil {
		// This is expected in CI environments without GPU drivers
		if !strings.Contains(err.Error(), "VK_ERROR_INCOMPATIBLE_DRIVER") &&
			!strings.Contains(err.Error(), "failed to create instance") {
			t.Errorf("Unexpected error type: %v", err)
		}
	} else {
		// If Vulkan init succeeds, clean up
		app.cleanup()
	}
}

func TestBenchmarkApp_GPUMonitoring(t *testing.T) {
	app := &BenchmarkApp{}

	// Test GPU monitoring initialization
	app.initGPUMonitoring()
	defer app.cleanupGPUMonitoring()

	// Try to get GPU stats (may return nil if no NVIDIA GPU)
	stats := app.getGPUStats()

	// This should not panic, even if no GPU is available
	if stats != nil {
		t.Logf("GPU stats available: temp=%d°C, mem_clock=%dMHz, gpu_clock=%dMHz",
			stats.Temperature, stats.MemoryClock, stats.GraphicsClock)
	} else {
		t.Log("GPU stats not available (expected in CI environment)")
	}
}

func TestBenchmarkApp_RenderFrame(t *testing.T) {
	app := &BenchmarkApp{
		startTime:     time.Now(),
		lastFrameTime: time.Now(),
	}

	initialFrame := app.frameCount
	initialAngle := app.rotationAngle

	// Render a few frames
	for i := 0; i < 10; i++ {
		app.renderFrame()
	}

	// Check that frame count increased
	if app.frameCount != initialFrame+10 {
		t.Errorf("Expected frame count %d, got %d", initialFrame+10, app.frameCount)
	}

	// Check that rotation angle changed
	if app.rotationAngle == initialAngle {
		t.Error("Rotation angle should have changed")
	}

	// Check that FPS was calculated
	if app.currentFPS <= 0 {
		t.Error("Current FPS should be positive")
	}
}

func TestBenchmarkApp_SimulateBenchmark(t *testing.T) {
	app := &BenchmarkApp{
		startTime:     time.Now(),
		lastFrameTime: time.Now(),
	}

	// Run simulated benchmark for a short duration
	startFrame := app.frameCount
	startTime := time.Now()

	// Simulate 30 frames (0.5 seconds at 60 FPS)
	for i := 0; i < 30; i++ {
		app.renderFrame()
		time.Sleep(time.Millisecond * 16) // ~60 FPS
	}

	duration := time.Since(startTime)

	// Verify frames were rendered
	if app.frameCount != startFrame+30 {
		t.Errorf("Expected %d frames, got %d", startFrame+30, app.frameCount)
	}

	// Verify reasonable duration (should be around 0.5 seconds)
	if duration < 400*time.Millisecond || duration > 800*time.Millisecond {
		t.Errorf("Unexpected duration: %v", duration)
	}

	// Verify rotation angle is within expected range
	expectedAngle := float32(30 * 0.01) // 30 frames * 0.01 rotation per frame
	if app.rotationAngle < expectedAngle*0.8 || app.rotationAngle > expectedAngle*1.2 {
		t.Errorf("Unexpected rotation angle: %f, expected around %f", app.rotationAngle, expectedAngle)
	}
}

func BenchmarkRenderFrame(b *testing.B) {
	app := &BenchmarkApp{
		startTime:     time.Now(),
		lastFrameTime: time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		app.renderFrame()
	}
}

func BenchmarkSimulateRenderingWork(b *testing.B) {
	app := &BenchmarkApp{
		rotationAngle: 1.0,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		app.simulateRenderingWork()
	}
}

func BenchmarkCalculateStabilityScore(b *testing.B) {
	app := &BenchmarkApp{
		frameTimesMs: make([]float64, 1000),
	}
	for i := range app.frameTimesMs {
		app.frameTimesMs[i] = 16.6 + float64(i%10)*0.1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		app.calculateStabilityScore()
	}
}

func TestFrameStatistics(t *testing.T) {
	start := time.Now()
	app := &BenchmarkApp{startTime: start, lastFrameTime: start, minFPS: math.Inf(1)}

	// 100 frames of 10ms followed by one of 50ms
	now := start
	for i := 0; i < 100; i++ {
		now = now.Add(10 * time.Millisecond)
		app.recordFrame(now)
	}
	app.recordFrame(now.Add(50 * time.Millisecond))

	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > want*0.001 {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	if app.frameCount != 101 {
		t.Errorf("frameCount = %d, want 101", app.frameCount)
	}
	near("average FPS", app.avgFPS, 101/1.05)
	near("minimum FPS", app.minFPS, 20)
	near("maximum FPS", app.maxFPS, 100)
	percentiles := app.calculateFrameTimePercentiles()
	near("median frame time", percentiles[50], 10)
	near("99th percentile frame time", percentiles[99], 10)
}

func TestParseConfiguration(t *testing.T) {
	config, err := parseConfiguration("benchmark", "ultra", "2560x1440", 0, 60)
	if err != nil {
		t.Fatalf("parseConfiguration failed: %v", err)
	}
	if config.Duration != defaultBenchmarkDuration || config.Resolution.Width != 2560 || config.Quality != QualityUltra {
		t.Errorf("unexpected configuration: %+v", config)
	}
	if config, err := parseConfiguration("stress", "low", "4k", 0, 60); err != nil || config.Duration != 0 {
		t.Errorf("a stress test without a duration must be infinite: %+v, %v", config, err)
	}

	for name, args := range map[string]struct {
		resolution string
		duration   time.Duration
		fps        int
	}{
		"resolution":   {"huge", 0, 60},
		"zero width":   {"0x100", 0, 60},
		"zero FPS":     {"1080p", 0, 0},
		"negative FPS": {"1080p", 0, -1},
		"duration":     {"1080p", -time.Second, 60},
	} {
		if _, err := parseConfiguration("stress", "low", args.resolution, args.duration, args.fps); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

// TestRunTest runs the whole loop including the monitoring goroutine; with
// -race it verifies the locking between the two.
func TestRunTest(t *testing.T) {
	for _, quality := range []GraphicsQuality{QualityLow, QualityUltra} {
		app := &BenchmarkApp{
			quality: quality, resolution: Resolution{64, 64, "64x64"}, targetFPS: 100,
			maxDuration: 1200 * time.Millisecond, monitoringEnabled: true, artifactDetection: true,
		}
		app.runTest()
		results := app.generateResults()
		if results.TotalFrames == 0 || results.AverageFPS > 110 {
			t.Errorf("quality %d: %d frames at %.1f FPS, want at most 100 FPS", quality, results.TotalFrames, results.AverageFPS)
		}
		if len(app.performanceLog) == 0 {
			t.Errorf("quality %d: no performance data was logged", quality)
		}
	}
}

func TestGPUWorkload(t *testing.T) {
	app := &BenchmarkApp{resolution: Resolution{100, 30, "100x30"}}
	if err := app.initVulkan(); err != nil {
		app.cleanup()
		t.Skipf("Vulkan is not available: %v", err)
	}
	defer app.cleanup()
	if err := app.initWorkload(); err != nil {
		t.Fatalf("initWorkload failed: %v", err)
	}
	for i := 0; i < 3; i++ {
		app.renderFrame()
	}
	if app.renderErr != nil || app.frameCount != 3 {
		t.Errorf("rendered %d frames, error %v; want 3 frames", app.frameCount, app.renderErr)
	}
}
