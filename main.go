//Assignment 1 -

package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

func bank(data interface{}, s string) {
	val := reflect.ValueOf(data)
	typ := reflect.TypeOf(data)
	if !val.IsValid() {
		fmt.Println(s, "Invalid value")
		return
	}

	switch val.Kind() {
	case reflect.Map:
		fmt.Println(s, "Type:", typ, "Value: Map")
		for _, key := range val.MapKeys() {
			fmt.Printf("%sKey (%v):\n", s+"  ", key)
			bank(val.MapIndex(key).Interface(), s+"    ")
		}
	case reflect.Slice, reflect.Array:
		fmt.Println(s, "Type:", typ, "Value: Slice")
		for i := 0; i < val.Len(); i++ {
			fmt.Printf("%sIndex [%d]:\n", s+"  ", i)
			bank(val.Index(i).Interface(), s+"    ")
		}
	default:
		fmt.Println(s, "Type:", typ, "Value:", val.Interface())
	}
}

func main() {
	input := `{
  		"name": "Tolexo Online Pvt. Ltd",
		"age_in_years": 8.5,
		"origin": "Noida",
		"head_office": "Noida, Uttar Pradesh",
		"address": [
			{
				"street": "91 Springboard",
				"landmark": "Axis Bank",
				"city": "Noida",
				"pincode": 201301,
				"state": "Uttar Pradesh"
			},
			{
				"street": "91 Springboard",
				"landmark": "Axis Bank",
				"city": "Noida",
				"pincode": 201301,
				"state": "Uttar Pradesh"
			}],
			"sponsers": {
				"name": "One"
			},
			"revenue": "19.8 million$",
			"no_of_employee": 630,
			"str_text": ["one", "two"],
			"int_text": [1, 3, 4]
			}`

	var data interface{}
	err := json.Unmarshal([]byte(input), &data)
	if err != nil {
		panic(err)
	}
	bank(data, "")
	fmt.Println("This concludes the assignment1")
}
