// Writes a .NET program from the text that pkg/clr makes (its types.go and
// emit.go describe it), or the manifest of the runtime.
//
//     able-writer --manifest
//     able-writer INPUT OUTPUT.dll
using System;
using System.Collections.Generic;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Reflection;
using System.Reflection.Emit;
using System.Reflection.Metadata;
using System.Reflection.Metadata.Ecma335;
using System.Reflection.PortableExecutable;
using System.Runtime.CompilerServices;
using System.Text;
using System.Threading.Tasks;
using able.net;

static class Writer {
    static int Main(string[] args) {
        if (args is ["--manifest"]) { Manifest.print(Console.Out); return 0; }
        if (args.Length != 2) { Console.Error.WriteLine("usage: able-writer --manifest | INPUT OUTPUT.dll"); return 2; }
        new Assembly(Path.GetFileNameWithoutExtension(args[1]), File.ReadLines(args[0]).GetEnumerator()).save(args[1]);
        return 0;
    }
}

/** How types are spelled, both ways. */
static class Names {
    public static readonly System.Reflection.Assembly Runtime = typeof(Str).Assembly;
    public static readonly Dictionary<string, Type> Known = new() {
        ["i1"] = typeof(sbyte), ["u1"] = typeof(byte), ["i2"] = typeof(short), ["u2"] = typeof(ushort), ["i4"] = typeof(int), ["u4"] = typeof(uint),
        ["i8"] = typeof(long), ["u8"] = typeof(ulong), ["r4"] = typeof(float), ["r8"] = typeof(double), ["bool"] = typeof(bool), ["ch"] = typeof(int),
        ["str"] = typeof(Str), ["obj"] = typeof(object), ["place"] = typeof(Place), ["void"] = typeof(void),
        ["C:java/lang/Throwable"] = typeof(Exception), ["C:java/lang/Exception"] = typeof(Exception), ["C:java/lang/RuntimeException"] = typeof(Exception),
        ["C:java/lang/OutOfMemoryError"] = typeof(OutOfMemoryException), ["C:java/lang/ArithmeticException"] = typeof(ArithmeticException),
    };
    public static readonly Dictionary<Type, string> Short = Known.GroupBy(k => k.Value).ToDictionary(g => g.Key, g => g.First().Key);

    public static string of(Type t) {
        if (t.IsGenericParameter) return "T";
        if (Short.TryGetValue(t, out string name)) return name;
        if (t.IsArray) return "[]" + of(t.GetElementType());
        if (t.IsByRef) return "&" + of(t.GetElementType());
        if (t.IsGenericType) {
            string kind = kindOf(t.GetGenericTypeDefinition());
            return kind == null ? null : kind + "(" + of(t.GetGenericArguments()[0]) + ")";
        }
        return t.Assembly == Runtime ? "C:" + t.FullName.Replace('.', '/').Replace('+', '$') : null;
    }
    public static string kindOf(Type t) => t == typeof(Array<>) ? "arr" : t == typeof(Result<>) ? "res" : t == typeof(Option<>) ? "opt" : t == typeof(Maybe<>) ? "may" : null;
    /** A field whose name a method has too ends in "_" here. */
    public static string field(string name) => name.TrimEnd('_');
    /** The same of a method whose name a field has; "dollar_x" is the JVM's "$x" (names.go). */
    public static string method(string name) => name.TrimEnd('_');
}

static class Manifest {
    const BindingFlags Own = BindingFlags.Public | BindingFlags.Instance | BindingFlags.Static | BindingFlags.DeclaredOnly;

    /** A struct of the two words of a union is spelled as one. */
    static string spelled(string row) => row.Replace("C:able/prog/Heard", "V:able/prog/Heard");

    public static void print(TextWriter output) {
        foreach (var t in Names.Runtime.GetExportedTypes().OrderBy(t => t.FullName, StringComparer.Ordinal)) {
            string name = t.IsGenericTypeDefinition && Names.kindOf(t) is string kind ? kind + "(T)" : Names.of(t);
            if (name == null || name == "str") continue;
            output.WriteLine(spelled($"type {name} {(t.IsInterface ? "interface" : t.IsAbstract && t.IsSealed ? "static" : "class")}"));
            foreach (var m in t.GetMethods(Own)) member(output, name, m, Names.method(m.Name), m.ReturnType);
            foreach (var c in t.GetConstructors(Own)) member(output, name, c, "<init>", typeof(void));
            foreach (var f in t.GetFields(Own))
                if (Names.of(f.FieldType) is string type) output.WriteLine(spelled($"field {name} {place(f.IsStatic)} {Names.field(f.Name)} {type}"));
        }
    }
    /** What a function does to its caller's objects: its own statement, or that of its class. */
    static string effect(MethodBase m) => (m.GetCustomAttribute<EffectAttribute>() ?? m.DeclaringType.GetCustomAttribute<EffectAttribute>())?.words;
    static string place(bool isStatic) => isStatic ? "static" : "instance";
    static void member(TextWriter output, string type, MethodBase m, string name, Type result) {
        bool pauses = typeof(Task).IsAssignableFrom(result);
        if (pauses) result = result.IsGenericType ? result.GetGenericArguments()[0] : typeof(void);
        string[] words = [Names.of(result), .. m.GetParameters().Select(p => Names.of(p.ParameterType))];
        if (!words.Contains(null) && !m.IsGenericMethod) output.WriteLine(spelled($"method {type} {place(m.IsStatic)} {name} {string.Join(' ', words)} ! {effect(m)}{(pauses ? " pauses" : "")}"));
    }
}

/** The assembly of a program. */
sealed class Assembly {
    readonly IEnumerator<string> lines;
    readonly PersistedAssemblyBuilder assembly;
    readonly ModuleBuilder module;
    readonly Dictionary<string, TypeBuilder> types = new();
    readonly Dictionary<string, MethodBase> methods = new();
    readonly Dictionary<string, FieldInfo> fields = new();
    readonly Dictionary<string, int> texts = new();
    readonly List<(string method, ILGenerator il, string[] locals, List<string[]> code)> bodies = [];
    readonly List<string> places = [];
    readonly Dictionary<string, Type[]> faces = new();
    readonly StringBuilder sites = new();
    readonly TypeBuilder literals;
    readonly List<FieldBuilder> literalFields = [];
    readonly Dictionary<string, FieldBuilder> textObjects = new();

    public Assembly(string name, IEnumerator<string> lines) {
        this.lines = lines;
        assembly = new(new AssemblyName(name), typeof(object).Assembly);
        module = assembly.DefineDynamicModule(name);
        literals = module.DefineType("able.Literals", TypeAttributes.Abstract | TypeAttributes.Sealed | TypeAttributes.BeforeFieldInit);
        if (next()[0] != "able-clr") throw new InvalidDataException("not a program");
        var classes = new List<(TypeBuilder type, string[] head, List<string[]> fields, List<(string[] head, string[] locals, List<string[]> code)> methods)>();
        for (string[] w = next(); w[0] != "end"; w = next())
            if (w[0] == "place") places.Add(Encoding.UTF8.GetString(Convert.FromHexString(w[1]))); else classes.Add(read(w));
        foreach (var c in classes) {
            if (c.head[2] != "obj") c.type.SetParent(type(c.head[2]));
            foreach (string face in c.head[3..]) c.type.AddInterfaceImplementation(type(face));
            faces[c.head[1]] = c.head[2..].Select(type).ToArray();
            foreach (var f in c.fields) {
                var where = f[2] == "static" ? FieldAttributes.Static | FieldAttributes.Public : FieldAttributes.Public;
                fields[c.head[1] + " " + f[1]] = c.type.DefineField(f[1], type(f[3]), where);
            }
        }
        foreach (var c in classes) foreach (var m in c.methods) declare(c.type, c.head[1], m.head, m.locals, m.code);
        foreach (var (method, il, locals, code) in bodies) write(method, il, locals, code);
        writeTexts();
        foreach (var c in classes) c.type.CreateType();
        literals.CreateType();
    }

    string[] next() {
        if (!lines.MoveNext()) throw new InvalidDataException("the program ends early");
        return lines.Current.Replace("V:", "C:").Split(' '); // a union: its class says that it is a struct
    }

    (TypeBuilder, string[], List<string[]>, List<(string[], string[], List<string[]>)>) read(string[] head) {
        var kind = head[0] switch {
            "interface" => TypeAttributes.Interface | TypeAttributes.Abstract,
            "abstract" => TypeAttributes.Abstract | TypeAttributes.BeforeFieldInit,
            "class" => TypeAttributes.Class,
            "struct" => TypeAttributes.Sealed | TypeAttributes.SequentialLayout | TypeAttributes.BeforeFieldInit,
            _ => throw new InvalidDataException("unknown class: " + string.Join(' ', head)),
        };
        var type = module.DefineType(head[1].Replace('/', '.').Replace('$', '_'), kind | TypeAttributes.Public, head[0] == "struct" ? typeof(ValueType) : null);
        types["C:" + head[1]] = type;
        var fields = new List<string[]>();
        var methods = new List<(string[], string[], List<string[]>)>();
        for (string[] w = next(); w[0] != "end"; w = next()) {
            if (w[0] == "field") { fields.Add(w); continue; }
            var locals = new List<string>();
            var code = new List<string[]>();
            for (string[] o = next(); o[0] != "end"; o = next())
                if (o[0] == "local") locals.Add(o[1]); else code.Add(o);
            methods.Add((w, locals.ToArray(), code));
        }
        return (type, head, fields, methods);
    }

    Type type(string name) {
        if (Names.Known.TryGetValue(name, out var t)) return t;
        if (name.StartsWith("[]")) return type(name[2..]).MakeArrayType();
        if (name.StartsWith('&')) return type(name[1..]).MakeByRefType();
        if (name[^1] == ')') {
            var of = name[..3] switch { "arr" => typeof(Array<>), "res" => typeof(Result<>), "opt" => typeof(Option<>), "may" => typeof(Maybe<>), _ => throw new InvalidDataException(name) };
            return of.MakeGenericType(type(name[4..^1]));
        }
        if (types.TryGetValue(name, out var made)) return made;
        return Names.Runtime.GetType(name[2..].Replace('/', '.').Replace('$', '+')) ?? throw new InvalidDataException("no type " + name);
    }

    static string key(string type, string name, IEnumerable<string> signature) => type + " " + name + " " + string.Join(' ', signature);

    void declare(TypeBuilder type, string owner, string[] head, string[] locals, List<string[]> code) {
        string name = head[1];
        Type result = this.type(head[3]);
        Type[] args = head[4..].Select(this.type).ToArray();
        string id = key("C:" + owner, name, head[3..]);
        if (name is "<init>" or "<clinit>") {
            var made = name == "<clinit>" ? type.DefineTypeInitializer()
                : type.DefineConstructor(MethodAttributes.Public | MethodAttributes.HideBySig, CallingConventions.Standard, args);
            methods[id] = made;
            bodies.Add((Trace.name(type, name, args), made.GetILGenerator(), locals, code));
            return;
        }
        string[] kind = head[2].Split('-');
        bool whole = kind.Contains("whole"), pausing = kind.Contains("pausing");
        if (pausing) result = result == typeof(void) ? typeof(Task) : typeof(Task<>).MakeGenericType(result);
        var how = MethodAttributes.Public | MethodAttributes.HideBySig | kind[0] switch {
            "static" => MethodAttributes.Static,
            "virtual" => MethodAttributes.Virtual,
            "abstract" => MethodAttributes.Virtual | MethodAttributes.Abstract,
            _ => default,
        };
        var method = type.DefineMethod(name, how, result, args);
        if (kind.Contains("slot")) {
            string slot = name[..^"$slot".Length];
            var asked = faces[owner].SelectMany(t => t is TypeBuilder ? [] : t.GetMethods())
                .Single(m => m.Name == slot && m.IsAbstract && m.GetParameters().Select(p => p.ParameterType).SequenceEqual(args));
            type.DefineMethodOverride(method, asked);
        }
        methods[id] = method;
        method.SetImplementationFlags((whole ? MethodImplAttributes.NoInlining : 0) | (pausing && kind[0] != "abstract" ? (MethodImplAttributes)MethodImplOptions.Async : 0));
        if (kind[0] != "abstract") bodies.Add((Trace.name(type, name, args), method.GetILGenerator(), locals, code));
    }

    MethodBase method(string[] w) {
        string id = key(w[1], w[2], w[4..]);
        if (methods.TryGetValue(id, out var found)) return found;
        if (w[1] == "obj") return typeof(object).GetConstructor([]);
        // Some of Java's classes are classes of .NET, and a class of ours has their methods.
        var helpers = w[3] == "static" && w[1].StartsWith("C:java/") ? Names.Runtime.GetType(w[1][2..].Replace('/', '.').Replace('$', '+')) : null;
        var t = helpers ?? type(w[1]);
        bool generic = t.IsGenericType;
        var of = generic ? t.GetGenericTypeDefinition() : t;
        const BindingFlags all = BindingFlags.Public | BindingFlags.Instance | BindingFlags.Static;
        string element = generic ? w[1][4..^1] : "";
        IEnumerable<MethodBase> candidates = w[2] == "<init>" ? of.GetConstructors(all) : of.GetMethods(all).Where(m => Names.method(m.Name) == w[2]);
        foreach (MethodBase m in candidates) {
            if (m.IsStatic != (w[3] == "static")) continue;
            if (!m.GetParameters().Select(p => named(p.ParameterType, element)).SequenceEqual(w[5..])) continue;
            if (!generic) return methods[id] = m;
            return methods[id] = element.Contains("C:") && holds(t)
                ? m is ConstructorInfo c ? TypeBuilder.GetConstructor(t, c) : TypeBuilder.GetMethod(t, (MethodInfo)m)
                : MethodBase.GetMethodFromHandle(m.MethodHandle, t.TypeHandle);
        }
        throw new InvalidDataException("no method " + id);
    }

    /** Whether a type names one that is being made here. */
    static bool holds(Type t) => t is TypeBuilder || t.HasElementType && holds(t.GetElementType()) || t.IsGenericType && t.GetGenericArguments().Any(holds);

    static string named(Type t, string element) {
        if (t.IsGenericParameter) return element;
        if (t.IsArray && t.GetElementType().IsGenericParameter) return "[]" + element;
        return Names.of(t) is string name ? name.Replace("(T)", "(" + element + ")") : null;
    }

    FieldInfo field(string[] w) {
        string id = w[1] + " " + w[2];
        if (w[1].StartsWith("C:") && fields.TryGetValue(id[2..], out var made)) return made;
        if (fields.TryGetValue(id, out made)) return made;
        var t = type(w[1]);
        const BindingFlags all = BindingFlags.Public | BindingFlags.Instance | BindingFlags.Static;
        var of = t.IsGenericType ? t.GetGenericTypeDefinition() : t;
        var found = of.GetFields(all).FirstOrDefault(f => Names.field(f.Name) == w[2]) ?? throw new InvalidDataException("no field " + id);
        if (t.IsGenericType) found = holds(t) ? TypeBuilder.GetField(t, found) : t.GetField(found.Name, all);
        return fields[id] = found;
    }

    static readonly Dictionary<string, OpCode> Codes = typeof(OpCodes).GetFields().Where(f => f.FieldType == typeof(OpCode))
        .Select(f => (OpCode)f.GetValue(null)).ToDictionary(c => c.Name);

    /**
     * The code of a method. "site PLACE CALLEE" tells where in the source the
     * next instruction is that may fail; the table of sites keeps its offset.
     */
    void write(string title, ILGenerator il, string[] locals, List<string[]> code) {
        foreach (string local in locals) il.DeclareLocal(type(local));
        var labels = new Dictionary<string, Label>();
        Label label(string name) => labels.TryGetValue(name, out var l) ? l : labels[name] = il.DefineLabel();
        string[] site = null;
        var row = new StringBuilder(title);
        foreach (var w in code) {
            if (site != null && (w[0] is "call" or "callvirt" && w[1] != "C:able/net/Ops" || w[0].Contains(".ovf"))) {
                row.Append($"\t{il.ILOffset}\t{site[1]}\t{site[2]}");
                site = null;
            }
            switch (w[0]) {
                case "site": site = w; continue;
                case "barrier": il.Emit(OpCodes.Call, typeof(System.Threading.Volatile).GetMethod("WriteBarrier")); continue;
                case "await" or "wait": il.Emit(OpCodes.Call, take(w[0], type(w[1]))); break;
                case ":": il.MarkLabel(label(w[1])); break;
                case "box.union": box(il, w[1]); break;
                case "unbox.union": unbox(il, type(w[1])); break;
                case "try": il.BeginExceptionBlock(); break;
                case "catch": il.BeginCatchBlock(type(w[1])); break;
                case "endtry": il.EndExceptionBlock(); break;
                case "str": il.Emit(OpCodes.Ldsfld, text(w.Length > 1 ? w[1] : "")); break;
                case "strobj": il.Emit(OpCodes.Ldsfld, textObject(w.Length > 1 ? w[1] : "")); break;
                case "ldc.i4": il.Emit(OpCodes.Ldc_I4, int.Parse(w[1], CultureInfo.InvariantCulture)); break;
                case "ldc.i8": il.Emit(OpCodes.Ldc_I8, long.Parse(w[1], CultureInfo.InvariantCulture)); break;
                case "ldc.r4": il.Emit(OpCodes.Ldc_R4, BitConverter.Int32BitsToSingle((int)uint.Parse(w[1], NumberStyles.HexNumber))); break;
                case "ldc.r8": il.Emit(OpCodes.Ldc_R8, BitConverter.Int64BitsToDouble((long)ulong.Parse(w[1], NumberStyles.HexNumber))); break;
                case "ldloc" or "stloc" or "ldloca": il.Emit(Codes[w[0]], (short)int.Parse(w[1])); break;
                case "ldarg": il.Emit(OpCodes.Ldarg, (short)int.Parse(w[1])); break;
                case "ldfld" or "stfld" or "ldsfld" or "stsfld": il.Emit(Codes[w[0]], field(w)); break;
                case "call" or "callvirt" or "newobj":
                    if (method(w) is MethodInfo m) il.Emit(Codes[w[0]], m); else il.Emit(Codes[w[0]], (ConstructorInfo)method(w));
                    break;
                default:
                    var op = Codes[w[0]];
                    if (op.OperandType == OperandType.InlineNone) il.Emit(op);
                    else if (op.OperandType is OperandType.InlineBrTarget) il.Emit(op, label(w[1]));
                    else if (op.OperandType is OperandType.InlineType or OperandType.InlineTok) il.Emit(op, type(w[1]));
                    else throw new InvalidDataException("unknown instruction " + string.Join(' ', w));
                    break;
            }
        }
        if (row.Length > title.Length) sites.Append(row).Append('\n');
    }

    /** A union as an object: null, if it is none. */
    void box(ILGenerator il, string union) {
        Label some = il.DefineLabel(), done = il.DefineLabel();
        il.Emit(OpCodes.Dup);
        il.Emit(OpCodes.Ldfld, fields[union[2..] + " value"]);
        il.Emit(OpCodes.Brtrue, some);
        il.Emit(OpCodes.Dup);
        il.Emit(OpCodes.Ldfld, fields[union[2..] + " bits"]);
        il.Emit(OpCodes.Brtrue, some);
        il.Emit(OpCodes.Pop);
        il.Emit(OpCodes.Ldnull);
        il.Emit(OpCodes.Br, done);
        il.MarkLabel(some);
        il.Emit(OpCodes.Box, type(union));
        il.MarkLabel(done);
    }

    static void unbox(ILGenerator il, Type union) {
        Label some = il.DefineLabel(), done = il.DefineLabel();
        il.Emit(OpCodes.Dup);
        il.Emit(OpCodes.Brtrue, some);
        il.Emit(OpCodes.Pop);
        il.Emit(OpCodes.Ldloc, il.DeclareLocal(union)); // zeros
        il.Emit(OpCodes.Br, done);
        il.MarkLabel(some);
        il.Emit(OpCodes.Unbox_Any, union);
        il.MarkLabel(done);
    }

    /** Takes the result of a call that returned a Task: pausing, or with the thread. */
    static MethodInfo take(string how, Type result) {
        var of = how == "await" ? typeof(AsyncHelpers) : typeof(Fiber);
        string name = how == "await" ? "Await" : "wait";
        if (result == typeof(void)) return of.GetMethod(name, [typeof(Task)]);
        return of.GetMethods().Single(m => m.Name == name && m.IsGenericMethod && m.GetParameters()[0].ParameterType.Name == "Task`1").MakeGenericMethod(result);
    }

    FieldInfo text(string hex) {
        if (!texts.TryGetValue(hex, out int i)) {
            texts[hex] = i = literalFields.Count;
            literalFields.Add(literals.DefineField("t" + i, typeof(Str), FieldAttributes.Public | FieldAttributes.Static | FieldAttributes.InitOnly));
        }
        return literalFields[i];
    }

    /** The one object of a text, where the program asks for objects. */
    FieldInfo textObject(string hex) {
        text(hex);
        if (!textObjects.TryGetValue(hex, out var field))
            textObjects[hex] = field = literals.DefineField("o" + texts[hex], typeof(object), FieldAttributes.Public | FieldAttributes.Static | FieldAttributes.InitOnly);
        return field;
    }

    void writeTexts() {
        if (texts.Count == 0) return;
        var il = literals.DefineTypeInitializer().GetILGenerator();
        foreach (var (hex, i) in texts) {
            byte[] bytes = Convert.FromHexString(hex);
            il.Emit(OpCodes.Ldstr, Encoding.UTF8.GetString(bytes));
            il.Emit(OpCodes.Call, typeof(Str).GetMethod("of"));
            if (textObjects.TryGetValue(hex, out var o)) {
                il.Emit(OpCodes.Dup);
                il.Emit(OpCodes.Box, typeof(Str));
                il.Emit(OpCodes.Stsfld, o);
            }
            il.Emit(OpCodes.Stsfld, literalFields[i]);
        }
        il.Emit(OpCodes.Ret);
    }

    /** Main hands the program to the runtime, with the places of errors. */
    public void save(string path) {
        var start = module.DefineType("able.Main", TypeAttributes.Public | TypeAttributes.Abstract | TypeAttributes.Sealed);
        var texts = start.DefineMethod("places", MethodAttributes.Static, typeof(string), []);
        var il = texts.GetILGenerator();
        il.Emit(OpCodes.Ldstr, string.Join('\u0001', places) + '\u0002' + sites);
        il.Emit(OpCodes.Ret);
        var main = start.DefineMethod("Main", MethodAttributes.Public | MethodAttributes.Static, typeof(int), [typeof(string[])]);
        il = main.GetILGenerator();
        il.Emit(OpCodes.Ldarg_0);
        il.Emit(OpCodes.Newobj, (ConstructorInfo)methods[key("C:able/prog/Entry", "<init>", ["void"])]);
        void function(MethodInfo of, Type type) {
            il.Emit(OpCodes.Ldnull);
            il.Emit(OpCodes.Ldftn, of);
            il.Emit(OpCodes.Newobj, type.GetConstructor([typeof(object), typeof(nint)]));
        }
        function(texts, typeof(Func<string>));
        function((MethodInfo)methods[key("C:able/prog/ExitStatusTable", "exitStatus", ["i4", "obj"])], typeof(Func<object, int>));
        il.Emit(OpCodes.Call, typeof(Launch).GetMethod("run"));
        il.Emit(OpCodes.Ret);
        start.CreateType();
        var metadata = assembly.GenerateMetadata(out var ilStream, out var fieldData);
        var image = new ManagedPEBuilder(new PEHeaderBuilder(imageCharacteristics: Characteristics.ExecutableImage), new MetadataRootBuilder(metadata),
            ilStream, fieldData, entryPoint: MetadataTokens.MethodDefinitionHandle(main.MetadataToken));
        var blob = new BlobBuilder();
        image.Serialize(blob);
        using var file = File.Create(path);
        blob.WriteContentTo(file);
    }
}
