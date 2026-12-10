package support
import "reflect"
// IsNil reports nil interfaces and typed nil pointers, maps, or interfaces.
func IsNil(u any) bool {
	if u == nil {
		return true
	}
	v := reflect.ValueOf(u)

	return (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface || v.Kind() == reflect.Map) && v.IsNil()
}