package shadow

import "reflect"

// SourceNames returns value with SourceName applied to every string and map
// key in it.
func SourceNames[T any](value T) T {
	out, _ := unmark(reflect.ValueOf(&value).Elem()).Interface().(T)
	return out
}

func unmark(value reflect.Value) reflect.Value {
	switch value.Kind() {
	case reflect.String:
		return reflect.ValueOf(SourceName(value.String())).Convert(value.Type())
	case reflect.Struct:
		out := reflect.New(value.Type()).Elem()
		out.Set(value)
		for i := 0; i < value.NumField(); i++ {
			if value.Type().Field(i).IsExported() {
				out.Field(i).Set(unmark(value.Field(i)))
			}
		}
		return out
	case reflect.Slice:
		if value.IsNil() {
			return value
		}
		out := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
		for i := 0; i < value.Len(); i++ {
			out.Index(i).Set(unmark(value.Index(i)))
		}
		return out
	case reflect.Map:
		if value.IsNil() {
			return value
		}
		out := reflect.MakeMapWithSize(value.Type(), value.Len())
		for _, key := range value.MapKeys() {
			out.SetMapIndex(unmark(key), unmark(value.MapIndex(key)))
		}
		return out
	}
	return value
}
