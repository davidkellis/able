package semanticruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/interpreter"
	"able/interpreter-go/pkg/parser"
	ableruntime "able/interpreter-go/pkg/runtime"
)

type capturedCallableInventory struct {
	Application        string   `json:"application"`
	Factory            string   `json:"factory"`
	FactoryParameters  []string `json:"factory_parameters"`
	CaptureNames       []string `json:"capture_names"`
	CaptureRegisters   []uint32 `json:"capture_registers"`
	CaptureTypes       []string `json:"capture_types"`
	CallableParameters []string `json:"callable_parameters"`
	LoadedCaptures     []uint32 `json:"loaded_captures"`
	Invokes            []string `json:"invokes,omitempty"`
}

type capturedBindingSnapshot struct {
	Name  string
	ID    semanticabi.ObjectID
	Value int64
}

func TestCapturedCallableFactoryInventory(t *testing.T) {
	tests := []struct {
		application string
		factory     string
	}{
		{application: "concurrent_audio_voices", factory: "make_envelope"},
		{application: "concurrent_scene_tiles", factory: "make_shader"},
		{application: "concurrent_state_machines", factory: "make_adjuster"},
	}
	want := []capturedCallableInventory{
		{
			Application: "concurrent_audio_voices", Factory: "make_envelope",
			FactoryParameters:  []string{"i64", "i64", "i64", "i64"},
			CaptureNames:       []string{"attack", "decay", "sustain", "wobble"},
			CaptureRegisters:   []uint32{0, 1, 2, 3},
			CaptureTypes:       []string{"i64", "i64", "i64", "i64"},
			CallableParameters: []string{"dynamic", "dynamic", "dynamic"},
			LoadedCaptures:     []uint32{0, 1, 2, 3},
			Invokes:            []string{"min_i64", "min_i64", "max_i64"},
		},
		{
			Application: "concurrent_scene_tiles", Factory: "make_shader",
			FactoryParameters:  []string{"i64", "i64", "i64", "i64"},
			CaptureNames:       []string{"bands", "bias", "scale", "twist"},
			CaptureRegisters:   []uint32{2, 0, 1, 3},
			CaptureTypes:       []string{"i64", "i64", "i64", "i64"},
			CallableParameters: []string{"dynamic", "dynamic", "dynamic"},
			LoadedCaptures:     []uint32{0, 1, 2, 3},
			Invokes:            []string{"abs_i64", "abs_i64", "abs_i64"},
		},
		{
			Application: "concurrent_state_machines", Factory: "make_adjuster",
			FactoryParameters:  []string{"i64", "i64", "i64"},
			CaptureNames:       []string{"bias", "factor", "twist"},
			CaptureRegisters:   []uint32{0, 1, 2},
			CaptureTypes:       []string{"i64", "i64", "i64"},
			CallableParameters: []string{"dynamic", "dynamic", "dynamic"},
			LoadedCaptures:     []uint32{0, 1, 2},
		},
	}
	rows := make([]capturedCallableInventory, 0, len(tests))
	for index, test := range tests {
		program := loadStaticAssociationProgram(t, test.application, uint64(12_900+index))
		function, record := capturedProgramFunction(t, program, test.factory)
		image, err := semanticabi.Decode(record.Code)
		if err != nil {
			t.Fatal(err)
		}
		if len(image.Callables) != 1 {
			t.Fatalf("%s callables = %d, want 1", test.application, len(image.Callables))
		}
		callable, err := semanticabi.Decode(image.Callables[0].Code)
		if err != nil {
			t.Fatal(err)
		}
		row := capturedCallableInventory{Application: test.application, Factory: test.factory}
		factoryFunction := image.Functions[0]
		for register := uint32(0); register < factoryFunction.ParameterCount; register++ {
			row.FactoryParameters = append(row.FactoryParameters, staticAssociationImageType(image, image.RegisterTypes[factoryFunction.RegisterStart+register]))
		}
		for _, name := range image.Callables[0].CaptureNames {
			row.CaptureNames = append(row.CaptureNames, staticAssociationImageSymbol(image, name))
		}
		for _, instruction := range image.Instructions {
			if instruction.Opcode != semanticabi.OpMakeClosure {
				continue
			}
			row.CaptureRegisters = append(row.CaptureRegisters, instruction.Operands[3:]...)
			for _, register := range instruction.Operands[3:] {
				row.CaptureTypes = append(row.CaptureTypes, staticAssociationImageType(image, image.RegisterTypes[factoryFunction.RegisterStart+register]))
			}
		}
		callableFunction := callable.Functions[0]
		for register := uint32(0); register < callableFunction.ParameterCount; register++ {
			row.CallableParameters = append(row.CallableParameters, staticAssociationImageType(callable, callable.RegisterTypes[callableFunction.RegisterStart+register]))
		}
		for _, instruction := range callable.Instructions {
			if instruction.Opcode == semanticabi.OpLoadCapture {
				row.LoadedCaptures = append(row.LoadedCaptures, instruction.Operands[2])
			}
		}
		maskStaticAssociationArgumentBuiltin(t, program)
		instance, err := NewInstanceForProgram(program, FeatureSupport())
		if err != nil {
			t.Fatal(err)
		}
		executor, err := NewExecutor(instance, HostServices{})
		if err != nil {
			t.Fatal(err)
		}
		for _, callableID := range executor.functions[function].callables {
			for _, instruction := range executor.callables[callableID].code.instructions {
				if instruction.opcode != semanticabi.OpInvoke {
					continue
				}
				if instruction.dispatch.function == semanticabi.NoIndex {
					t.Fatalf("%s nested invoke is not a frozen function", test.application)
				}
				row.Invokes = append(row.Invokes, executor.symbol(program.Functions[instruction.dispatch.function].QualifiedName))
			}
		}
		rows = append(rows, row)
	}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("captured-callable inventory drifted:\n got: %#v\nwant: %#v", rows, want)
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	t.Logf("rows=%d bytes=%d sha256=%s inventory=%s", len(rows), len(encoded), hex.EncodeToString(digest[:]), encoded)
}

func TestCapturedCallableBindingIsolation(t *testing.T) {
	tests := []struct {
		application  string
		factory      string
		firstArgs    []int64
		firstValues  []int64
		secondArgs   []int64
		secondValues []int64
	}{
		{"concurrent_audio_voices", "make_envelope", []int64{521, 4096, 640, 3}, []int64{521, 4096, 640, 3}, []int64{733, 5120, 576, 5}, []int64{733, 5120, 576, 5}},
		{"concurrent_scene_tiles", "make_shader", []int64{11, 7, 17, 3}, []int64{17, 11, 7, 3}, []int64{17, 11, 19, 5}, []int64{19, 17, 11, 5}},
		{"concurrent_state_machines", "make_adjuster", []int64{11, 3, 5}, []int64{11, 3, 5}, []int64{17, 5, 7}, []int64{17, 5, 7}},
	}
	for index, test := range tests {
		t.Run(test.application, func(t *testing.T) {
			program := loadStaticAssociationProgram(t, test.application, uint64(13_000+index))
			maskStaticAssociationArgumentBuiltin(t, program)
			instance, err := NewInstanceForProgram(program, FeatureSupport())
			if err != nil {
				t.Fatal(err)
			}
			executor, err := NewExecutor(instance, HostServices{})
			if err != nil {
				t.Fatal(err)
			}
			closeExecutor := startCapturedCallableExecutor(t, executor)
			defer closeExecutor()
			factory := capturedCallableFunction(t, executor, test.factory)
			first := callCapturedFactory(t, executor, factory, test.firstArgs)
			holder := &executionFrame{registers: []executionValue{first}}
			executor.frames = append(executor.frames, holder)
			second := callCapturedFactory(t, executor, factory, test.secondArgs)
			executor.frames = executor.frames[:len(executor.frames)-1]
			firstBindings := capturedCallableBindings(t, executor, first)
			secondBindings := capturedCallableBindings(t, executor, second)
			if !reflect.DeepEqual(capturedBindingValues(firstBindings), test.firstValues) || !reflect.DeepEqual(capturedBindingValues(secondBindings), test.secondValues) {
				t.Fatalf("binding values = %v / %v, want %v / %v", firstBindings, secondBindings, test.firstValues, test.secondValues)
			}
			for _, left := range firstBindings {
				for _, right := range secondBindings {
					if left.ID == right.ID {
						t.Fatalf("factory invocations share BindingCell %v", left.ID)
					}
				}
			}
			t.Logf("first=%v second=%v", firstBindings, secondBindings)
		})
	}
}

func TestCapturedCallableFixedScalar(t *testing.T) {
	tests := []struct {
		application string
		factory     string
		factoryArgs []int64
		invoke      func(*testing.T, *Executor, executionValue) (executionValue, int64)
	}{
		{"concurrent_audio_voices", "make_envelope", []int64{521, 4096, 640, 3}, func(t *testing.T, executor *Executor, callable executionValue) (executionValue, int64) {
			return invokeCapturedCallable(t, executor, callable, capturedI64(317), capturedI64(123456), capturedI64(2)), 609
		}},
		{"concurrent_scene_tiles", "make_shader", []int64{11, 7, 17, 3}, func(t *testing.T, executor *Executor, callable executionValue) (executionValue, int64) {
			point := newCapturedCallableStruct(t, executor, "Point", map[string]int64{"x": -37, "y": 53})
			return invokeCapturedCallable(t, executor, callable, point, capturedI64(-19), capturedI64(2)), 217
		}},
		{"concurrent_state_machines", "make_adjuster", []int64{11, 3, 5}, func(t *testing.T, executor *Executor, callable executionValue) (executionValue, int64) {
			state := newCapturedCallableStruct(t, executor, "MachineState", map[string]int64{"machine": 2, "step": 7, "phase": 4, "value": 101, "checksum": 13, "accepted": 5, "redirected": 2})
			signal := newCapturedCallableStruct(t, executor, "Signal", map[string]int64{"code": 17, "weight": 23})
			return invokeCapturedCallable(t, executor, callable, state, signal, capturedI64(7)), 760
		}},
	}
	for index, test := range tests {
		t.Run(test.application, func(t *testing.T) {
			program := loadStaticAssociationProgram(t, test.application, uint64(13_100+index))
			maskStaticAssociationArgumentBuiltin(t, program)
			instance, err := NewInstanceForProgram(program, FeatureSupport())
			if err != nil {
				t.Fatal(err)
			}
			executor, err := NewExecutor(instance, HostServices{})
			if err != nil {
				t.Fatal(err)
			}
			closeExecutor := startCapturedCallableExecutor(t, executor)
			defer closeExecutor()
			callable := callCapturedFactory(t, executor, capturedCallableFunction(t, executor, test.factory), test.factoryArgs)
			holder := &executionFrame{registers: []executionValue{callable}}
			executor.frames = append(executor.frames, holder)
			result, want := test.invoke(t, executor, callable)
			executor.frames = executor.frames[:len(executor.frames)-1]
			if result.tag() != semanticabi.TagKindInteger || int64(result.payload()) != want {
				t.Fatalf("scalar = tag:%d aux:%d value:%d, want i64 %d", result.tag(), result.aux(), int64(result.payload()), want)
			}
			t.Logf("first_scalar=%d", want)
		})
	}
}

func TestCapturedCallableCanonicalFirstScalar(t *testing.T) {
	tests := []struct {
		name, source string
		want         int64
	}{
		{"concurrent_audio_voices", `
fn max_i64(a: i64, b: i64) -> i64 { if a > b { a } else { b } }
fn min_i64(a: i64, b: i64) -> i64 { if a < b { a } else { b } }
fn make_envelope(attack: i64, decay: i64, sustain: i64, wobble: i64) -> (i64, i64, i64) -> i64 {
  { sample_index, phase, lane =>
    attack_level := if sample_index >= attack { 1024_i64 } else { sample_index * 1024_i64 // attack }
    decay_level := if sample_index >= decay { sustain } else { 1024_i64 - (1024_i64 - sustain) * sample_index // decay }
    base := min_i64(attack_level, decay_level)
    modulation := (phase // 512_i64 + lane * 17_i64 + sample_index * wobble) % 97_i64
    max_i64(64_i64, min_i64(1024_i64, base + 48_i64 - modulation))
  }
}
make_envelope(521_i64, 4096_i64, 640_i64, 3_i64)(317_i64, 123456_i64, 2_i64)
`, 609},
		{"concurrent_scene_tiles", `
struct Point { x: i64, y: i64 }
fn abs_i64(value: i64) -> i64 { if value < 0_i64 { -value } else { value } }
fn make_shader(bias: i64, scale: i64, bands: i64, twist: i64) -> (Point, i64, i64) -> i64 {
  { point, distance, lane =>
    distance_abs := abs_i64(distance)
    band := (distance_abs + bias + lane * twist) % bands
    coordinate := (abs_i64(point.x) * 3_i64 + abs_i64(point.y) * 5_i64 + lane * 7_i64) % 251_i64
    (4096_i64 + bias * 11_i64 + coordinate + band * scale - distance_abs * twist) % 256_i64
  }
}
make_shader(11_i64, 7_i64, 17_i64, 3_i64)(Point { x: -37_i64, y: 53_i64 }, -19_i64, 2_i64)
`, 217},
		{"concurrent_state_machines", `
MODULUS: i64 := 1_000_003_i64
struct Signal { code: i64, weight: i64, active: bool }
struct MachineState { machine: i64, step: i64, phase: i64, value: i64, checksum: i64, accepted: i64, redirected: i64 }
fn make_adjuster(bias: i64, factor: i64, twist: i64) -> (MachineState, Signal, i64) -> i64 {
  { state, signal, gain =>
    (state.value * factor + state.phase * twist + signal.code * bias + signal.weight * gain + state.step + state.machine * 41_i64) % MODULUS
  }
}
make_adjuster(11_i64, 3_i64, 5_i64)(MachineState { machine: 2_i64, step: 7_i64, phase: 4_i64, value: 101_i64, checksum: 13_i64, accepted: 5_i64, redirected: 2_i64 }, Signal { code: 17_i64, weight: 23_i64, active: true }, 7_i64)
`, 760},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, lane := range []struct {
				name string
				run  func() *interpreter.Interpreter
			}{
				{"treewalker", interpreter.New}, {"bytecode", interpreter.NewBytecode},
			} {
				moduleParser, err := parser.NewModuleParser()
				if err != nil {
					t.Fatal(err)
				}
				module, err := moduleParser.ParseModule([]byte(test.source))
				moduleParser.Close()
				if err != nil {
					t.Fatal(err)
				}
				result, _, evalErr := lane.run().EvaluateModule(module)
				if evalErr != nil {
					t.Fatalf("%s: %v", lane.name, evalErr)
				}
				got, valueErr := capturedCanonicalInt(result)
				if valueErr != nil || got != test.want {
					t.Fatalf("%s scalar = %d (%v), want %d", lane.name, got, valueErr, test.want)
				}
				t.Logf("lane=%s first_scalar=%d", lane.name, got)
			}
		})
	}
}

func capturedProgramFunction(t *testing.T, program *semanticabi.ProgramImage, name string) (uint32, semanticabi.ProgramFunction) {
	t.Helper()
	for index, function := range program.Functions {
		if program.Strings[function.QualifiedName] == name {
			return uint32(index), function
		}
	}
	t.Fatalf("function %s not found", name)
	return semanticabi.NoIndex, semanticabi.ProgramFunction{}
}

func startCapturedCallableExecutor(t *testing.T, executor *Executor) func() {
	t.Helper()
	root, err := executor.instance.Roots().Open(RootGlobals)
	if err != nil {
		t.Fatal(err)
	}
	executor.globalRoot = root
	executor.frameRoot = executor.instance.Heap().OpenRootFrame()
	for index, code := range executor.initializers {
		result, runErr := executor.runCode(code, nil, nil)
		if runErr != nil {
			t.Fatalf("initializer %d: %v", index, runErr)
		}
		global := executor.program.Initializers[index].Global
		if global == semanticabi.NoIndex {
			continue
		}
		cell, materializeErr := executor.materializeValue(result)
		if materializeErr != nil {
			t.Fatal(materializeErr)
		}
		executor.globals[global], executor.globalSet[global] = cell, true
		if refreshErr := executor.refreshGlobalRoots(); refreshErr != nil {
			t.Fatal(refreshErr)
		}
	}
	return func() {
		if executor.scheduler != nil {
			executor.scheduler.release()
		}
		if err := executor.instance.Heap().CloseRootFrame(executor.frameRoot); err != nil {
			t.Error(err)
		}
		if err := executor.instance.Roots().Close(root); err != nil {
			t.Error(err)
		}
		executor.frameRoot, executor.globalRoot = 0, 0
	}
}

func capturedCallableFunction(t *testing.T, executor *Executor, name string) uint32 {
	t.Helper()
	function, _ := capturedProgramFunction(t, executor.program, name)
	return function
}

func capturedI64(value int64) executionValue {
	result, err := executionImmediate(semanticabi.TagKindInteger, 4, uint64(value))
	if err != nil {
		panic(err)
	}
	return result
}

func callCapturedFactory(t *testing.T, executor *Executor, factory uint32, arguments []int64) executionValue {
	t.Helper()
	values := make([]executionValue, len(arguments))
	for index, argument := range arguments {
		values[index] = capturedI64(argument)
	}
	result, err := executor.callFunction(factory, values)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func newCapturedCallableStruct(t *testing.T, executor *Executor, name string, fields map[string]int64) executionValue {
	t.Helper()
	definitions := executor.definitions[name]
	if len(definitions) != 1 {
		t.Fatalf("definition %s candidates = %v", name, definitions)
	}
	values := make(map[string]executionValue, len(fields))
	for field, value := range fields {
		values[field] = capturedI64(value)
	}
	result, err := executor.newStruct(definitions[0], values)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func invokeCapturedCallable(t *testing.T, executor *Executor, callable executionValue, arguments ...executionValue) executionValue {
	t.Helper()
	result, err := executor.invokeValue(callable, arguments)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func capturedCallableBindings(t *testing.T, executor *Executor, callable executionValue) []capturedBindingSnapshot {
	t.Helper()
	function, err := executor.instance.Heap().Resolve(semanticabi.ObjectID(callable.payload()))
	if err != nil {
		t.Fatal(err)
	}
	environment, err := executor.instance.Heap().Resolve(function.Fields[1].Objects[0])
	if err != nil {
		t.Fatal(err)
	}
	result := make([]capturedBindingSnapshot, 0, len(environment.Fields[1].Objects))
	for _, bindingID := range environment.Fields[1].Objects {
		binding, resolveErr := executor.instance.Heap().Resolve(bindingID)
		if resolveErr != nil {
			t.Fatal(resolveErr)
		}
		value, loadErr := executor.loadBinding(bindingID)
		if loadErr != nil {
			t.Fatal(loadErr)
		}
		result = append(result, capturedBindingSnapshot{Name: string(binding.Fields[0].Bytes), ID: bindingID, Value: int64(value.payload())})
	}
	return result
}

func capturedBindingValues(bindings []capturedBindingSnapshot) []int64 {
	result := make([]int64, len(bindings))
	for index, binding := range bindings {
		result[index] = binding.Value
	}
	return result
}

func capturedCanonicalInt(value ableruntime.Value) (int64, error) {
	current, ok := value.(ableruntime.IntegerValue)
	if !ok {
		return 0, fmt.Errorf("canonical value %T is not an integer", value)
	}
	result, ok := current.ToInt64()
	if !ok {
		return 0, fmt.Errorf("canonical integer does not fit i64")
	}
	return result, nil
}
