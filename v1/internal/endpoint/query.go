package endpoint

import (
	"fmt"
	"net/url"
	"reflect"
	"strconv"
)

// encodeQuery builds a query string the same way the Node SDK's qs.stringify
// does by default: slices become key[0]=a&key[1]=b and maps become key[sub]=v.
func encodeQuery(query map[string]any) string {
	q := url.Values{}
	for k, v := range query {
		addQueryValue(q, k, v)
	}
	return q.Encode()
}

func addQueryValue(q url.Values, key string, v any) {
	if v == nil {
		q.Add(key, "")
		return
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.Type().Elem().Kind() == reflect.Uint8 {
			break // []byte is a scalar, not a list
		}
		for i := 0; i < rv.Len(); i++ {
			addQueryValue(q, key+"["+strconv.Itoa(i)+"]", rv.Index(i).Interface())
		}
		return
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			break
		}
		iter := rv.MapRange()
		for iter.Next() {
			addQueryValue(q, key+"["+iter.Key().String()+"]", iter.Value().Interface())
		}
		return
	case reflect.Pointer:
		if rv.IsNil() {
			q.Add(key, "")
			return
		}
		addQueryValue(q, key, rv.Elem().Interface())
		return
	}

	q.Add(key, queryValue(v))
}

// queryValue converts a value to a query string value.
func queryValue(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case float64:
		if val == float64(int64(val)) {
			return strconv.FormatInt(int64(val), 10)
		}
		return strconv.FormatFloat(val, 'f', -1, 64)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case bool:
		return strconv.FormatBool(val)
	default:
		return fmt.Sprintf("%v", v)
	}
}
