package semanticruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"
)

const (
	sequenceHashOffset = uint64(1469598103934665603)
	sequenceHashPrime  = uint64(1099511628211)
)

type callbackSequenceCheckpoint struct {
	Application   string  `json:"application"`
	Lane          int64   `json:"lane"`
	Invocation    int64   `json:"invocation"`
	Input         []int64 `json:"input,omitempty"`
	Captures      []int64 `json:"captures,omitempty"`
	Returned      int64   `json:"returned,omitempty"`
	ConsumerInput int64   `json:"consumer_input,omitempty"`
	Truncated     int64   `json:"truncated,omitempty"`
	Euclidean     int64   `json:"euclidean,omitempty"`
	BeforeHash    uint64  `json:"before_hash"`
	TruncatedHash uint64  `json:"truncated_hash"`
	EuclideanHash uint64  `json:"euclidean_hash"`
}

func TestCallbackSequenceEuclideanBisection(t *testing.T) {
	rows := make([]callbackSequenceCheckpoint, 0, 9)
	for lane := int64(0); lane < 4; lane++ {
		rows = append(rows, audioSequenceCheckpoint(t, lane))
	}
	for lane := int64(0); lane < 4; lane++ {
		rows = append(rows, sceneSequenceCheckpoint(t, lane))
	}
	rows = append(rows, stateMachineSequenceCheckpoint())

	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	t.Logf("rows=%s", encoded)
	t.Logf("bytes=%d sha256=%s", len(encoded), hex.EncodeToString(digest[:]))
	const wantSHA256 = "492a5f800229cdeadfeccc6a7f565f3724ef3d00943b0b8fcda270e1b926481f"
	if len(rows) != 9 || len(encoded) != 2280 || hex.EncodeToString(digest[:]) != wantSHA256 {
		t.Fatalf("checkpoint inventory drifted: rows=%d bytes=%d sha256=%s", len(rows), len(encoded), hex.EncodeToString(digest[:]))
	}
	for _, row := range rows[:4] {
		if row.Invocation < 0 || row.BeforeHash == 0 ||
			row.TruncatedHash == row.EuclideanHash || row.Truncated == row.Euclidean {
			t.Fatalf("audio checkpoint did not isolate a consumer divergence: %+v", row)
		}
	}
	for _, row := range rows[4:8] {
		if row.Lane%2 == 0 {
			if row.Invocation != -1 || row.TruncatedHash != row.EuclideanHash {
				t.Fatalf("octagon control diverged: %+v", row)
			}
			continue
		}
		if row.Invocation < 0 || row.TruncatedHash == row.EuclideanHash ||
			row.Truncated == row.Euclidean {
			t.Fatalf("box checkpoint did not isolate an input divergence: %+v", row)
		}
	}
	state := rows[8]
	if state.Invocation != -1 || state.TruncatedHash != state.EuclideanHash {
		t.Fatalf("state-machine control diverged: %+v", state)
	}
}

type audioSequenceConfig struct {
	attack, decay, sustain, wobble int64
	phase, step, drift             int64
	triangle                       bool
	threshold, high, low           int64
	center, scale, bias            int64
}

func audioSequenceCheckpoint(t *testing.T, lane int64) callbackSequenceCheckpoint {
	t.Helper()
	configs := []audioSequenceConfig{
		{attack: 521, decay: 4096, sustain: 640, wobble: 3, phase: 101, step: 173, drift: 3, threshold: 21000, high: 1400, low: -1100, bias: 7},
		{attack: 733, decay: 5120, sustain: 576, wobble: 5, phase: 4093, step: 257, drift: 5, triangle: true, center: 1350, scale: 11, bias: -13},
		{attack: 911, decay: 6144, sustain: 704, wobble: 7, phase: 8191, step: 331, drift: 7, threshold: 39000, high: 900, low: -1600, bias: 19},
		{attack: 1103, decay: 7168, sustain: 512, wobble: 11, phase: 12289, step: 419, drift: 11, triangle: true, center: 1750, scale: 15, bias: 23},
	}
	config := configs[lane]
	truncatedHash, euclideanHash := sequenceHashOffset, sequenceHashOffset
	for index := int64(0); index < 8192; index++ {
		level := audioEnvelope(config, index, lane)
		raw := config.low
		if config.triangle {
			folded := config.phase % 32768
			distance := sequenceAbs(folded - 16384)
			raw = (16384-distance)*config.scale/64 - config.center
		} else if config.phase < config.threshold {
			raw = config.high
		}
		dividend := raw * level
		truncated := dividend/1024 + config.bias
		quotient, _ := euclideanDivModSmall(dividend, 1024)
		euclidean := quotient + config.bias
		before := truncatedHash
		common := []int64{index, config.phase, lane, config.attack, config.decay, config.sustain, config.wobble, level, raw}
		truncatedHash = sequenceHash(truncatedHash, append(common, truncated)...)
		euclideanHash = sequenceHash(euclideanHash, append(common, euclidean)...)
		if truncated != euclidean {
			return callbackSequenceCheckpoint{
				Application: "concurrent_audio_voices", Lane: lane, Invocation: index,
				Input: []int64{index, config.phase, lane}, Captures: []int64{config.attack, config.decay, config.sustain, config.wobble},
				Returned: level, ConsumerInput: dividend, Truncated: truncated, Euclidean: euclidean,
				BeforeHash: before, TruncatedHash: truncatedHash, EuclideanHash: euclideanHash,
			}
		}
		delta := (index+lane*3)%9 - 4
		config.step = 64 + sequencePositiveMod(config.step+config.drift+delta, 4096)
		config.phase = sequencePositiveMod(config.phase+config.step, 65536)
	}
	t.Fatalf("audio lane %d had no signed division divergence", lane)
	return callbackSequenceCheckpoint{}
}

func audioEnvelope(config audioSequenceConfig, index, lane int64) int64 {
	attackLevel := int64(1024)
	if index < config.attack {
		attackLevel = index * 1024 / config.attack
	}
	decayLevel := config.sustain
	if index < config.decay {
		decayLevel = 1024 - (1024-config.sustain)*index/config.decay
	}
	base := sequenceMin(attackLevel, decayLevel)
	modulation := (config.phase/512 + lane*17 + index*config.wobble) % 97
	return sequenceMax(64, sequenceMin(1024, base+48-modulation))
}

type sceneSequenceConfig struct {
	bias, scale, bands, twist    int64
	originX, originY             int64
	centerX, centerY             int64
	radius, skew                 int64
	halfWidth, halfHeight, bevel int64
	box                          bool
}

func sceneSequenceCheckpoint(t *testing.T, lane int64) callbackSequenceCheckpoint {
	t.Helper()
	configs := []sceneSequenceConfig{
		{bias: 11, scale: 7, bands: 17, twist: 3, centerX: 91, centerY: 67, radius: 58, skew: 3},
		{bias: 17, scale: 11, bands: 19, twist: 5, originX: 168, centerX: 257, centerY: 71, halfWidth: 53, halfHeight: 41, bevel: 5, box: true},
		{bias: 23, scale: 13, bands: 23, twist: 7, originY: 152, centerX: 83, centerY: 221, radius: 64, skew: 7},
		{bias: 29, scale: 17, bands: 29, twist: 11, originX: 168, originY: 152, centerX: 251, centerY: 217, halfWidth: 47, halfHeight: 55, bevel: 9, box: true},
	}
	config := configs[lane]
	truncatedHash, euclideanHash := sequenceHashOffset, sequenceHashOffset
	for invocation := int64(0); invocation < 64*48; invocation++ {
		row, column := invocation/64, invocation%64
		x, y := config.originX+column*3, config.originY+row*3
		truncatedDistance, euclideanDistance, consumerInput := sceneDistances(config, x, y)
		truncatedIntensity := sceneShader(config, x, y, truncatedDistance, lane, false)
		euclideanIntensity := sceneShader(config, x, y, euclideanDistance, lane, true)
		before := truncatedHash
		common := []int64{x, y, lane, config.bias, config.scale, config.bands, config.twist}
		truncatedHash = sequenceHash(truncatedHash, append(common, truncatedDistance, truncatedIntensity)...)
		euclideanHash = sequenceHash(euclideanHash, append(common, euclideanDistance, euclideanIntensity)...)
		if truncatedDistance != euclideanDistance || truncatedIntensity != euclideanIntensity {
			return callbackSequenceCheckpoint{
				Application: "concurrent_scene_tiles", Lane: lane, Invocation: invocation,
				Input: []int64{x, y, lane}, Captures: []int64{config.bias, config.scale, config.bands, config.twist},
				Returned: euclideanIntensity, ConsumerInput: consumerInput,
				Truncated: truncatedDistance, Euclidean: euclideanDistance,
				BeforeHash: before, TruncatedHash: truncatedHash, EuclideanHash: euclideanHash,
			}
		}
	}
	return callbackSequenceCheckpoint{
		Application: "concurrent_scene_tiles", Lane: lane, Invocation: -1,
		BeforeHash: truncatedHash, TruncatedHash: truncatedHash, EuclideanHash: euclideanHash,
	}
}

func sceneDistances(config sceneSequenceConfig, x, y int64) (int64, int64, int64) {
	dx, dy := sequenceAbs(x-config.centerX), sequenceAbs(y-config.centerY)
	if !config.box {
		minor := sequenceMin(dx, dy)
		distance := sequenceMax(dx, dy) + minor/2 - config.radius + config.skew
		return distance, distance, minor
	}
	dx -= config.halfWidth
	dy -= config.halfHeight
	outside := sequenceMax(dx, dy)
	inside := sequenceMin(outside, 0)
	corner := sequenceMax(dx, 0) + sequenceMax(dy, 0)
	truncated := outside + corner/3 + inside/2 - config.bevel
	insideQuotient, _ := euclideanDivModSmall(inside, 2)
	euclidean := outside + corner/3 + insideQuotient - config.bevel
	return truncated, euclidean, inside
}

func sceneShader(config sceneSequenceConfig, x, y, distance, lane int64, euclidean bool) int64 {
	distanceAbs := sequenceAbs(distance)
	band := (distanceAbs + config.bias + lane*config.twist) % config.bands
	coordinate := (sequenceAbs(x)*3 + sequenceAbs(y)*5 + lane*7) % 251
	value := 4096 + config.bias*11 + coordinate + band*config.scale - distanceAbs*config.twist
	if euclidean {
		_, remainder := euclideanDivModSmall(value, 256)
		return remainder
	}
	return value % 256
}

func stateMachineSequenceCheckpoint() callbackSequenceCheckpoint {
	configs := []stateSequenceConfig{
		{gate: true, threshold: 5, gain: 3, bias: 11, factor: 3, twist: 5},
		{period: 7, offset: 11, bias: 17, factor: 5, twist: 7},
		{gate: true, threshold: 9, gain: 5, bias: 23, factor: 7, twist: 11},
		{period: 9, offset: 17, bias: 29, factor: 11, twist: 13},
	}
	hash := sequenceHashOffset
	for machine, config := range configs {
		state := stateSequenceState{
			machine: int64(machine), phase: (int64(machine)*3 + 1) % 11,
			value: (int64(machine)*97 + 41) % 1_000_003,
		}
		for state.step < 2048 {
			code := (state.step*37 + state.machine*17 + 11) % 101
			weight := (state.step*19+state.machine*23+7)%97 + 1
			active := (state.step+state.machine*3)%5 != 0
			gain := config.offset
			var marker int64
			var accepted bool
			if config.gate {
				gain = config.gain
				marker = (code + state.phase + config.threshold) % 13
				accepted = active || marker < 8
			} else {
				marker = (state.step + code + config.offset) % config.period
				accepted = marker != 0 && (active || weight%3 != 0)
			}
			raw := (state.value*config.factor + state.phase*config.twist +
				code*config.bias + weight*gain + state.step + state.machine*41) % 1_000_003
			var delta int64
			if config.gate && accepted {
				delta = (raw + marker*config.gain) % 1_000_003
			} else if config.gate {
				delta = (raw + config.threshold*29 + weight) % 1_000_003
			} else if accepted {
				delta = (raw + config.offset*17 + marker*31) % 1_000_003
			} else {
				delta = (raw + config.period*37 + state.phase*5) % 1_000_003
			}
			acceptancePhase := int64(3)
			if accepted {
				acceptancePhase = 1
			}
			nextPhase := (state.phase + code + acceptancePhase + state.machine) % 11
			nextValue := (state.value*67 + delta + weight*11 + nextPhase*13 + state.step*3) % 1_000_003
			hash = sequenceHash(hash,
				state.machine, state.step, state.phase, state.value,
				code, weight, sequenceBoolInt(active),
				config.bias, config.factor, config.twist, gain, raw,
				delta, nextPhase, nextValue, sequenceBoolInt(accepted),
			)
			state.step++
			state.phase = nextPhase
			state.value = nextValue
		}
	}
	return callbackSequenceCheckpoint{
		Application: "concurrent_state_machines", Lane: -1, Invocation: -1,
		BeforeHash: hash, TruncatedHash: hash, EuclideanHash: hash,
	}
}

type stateSequenceConfig struct {
	gate                bool
	threshold, gain     int64
	period, offset      int64
	bias, factor, twist int64
}

type stateSequenceState struct {
	machine, step, phase, value int64
}

func sequenceBoolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}

func sequenceHash(current uint64, values ...int64) uint64 {
	for _, value := range values {
		current ^= uint64(value)
		current *= sequenceHashPrime
	}
	return current
}

func sequenceAbs(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}

func sequenceMin(left, right int64) int64 {
	if left < right {
		return left
	}
	return right
}

func sequenceMax(left, right int64) int64 {
	if left > right {
		return left
	}
	return right
}

func sequencePositiveMod(value, modulus int64) int64 {
	remainder := value % modulus
	if remainder < 0 {
		return remainder + modulus
	}
	return remainder
}
