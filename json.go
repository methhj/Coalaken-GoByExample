package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Response1 struct {
	Page   int
	Fruits []string
}

type Response2 struct {
	Page   int      `json:"page"`
	Fruits []string `json:"fruits"`
}

var pln = fmt.Println

func main() {
	bolB, _ := json.Marshal(true)
	pln(string(bolB))

	intB, _ := json.Marshal(1)
	pln(string(intB))

	fltB, _ := json.Marshal(2.38)
	pln(string(fltB))

	strB, _ := json.Marshal("gopher")
	pln(string(strB))

	slcD := []string{"apple", "banana", "kiwi"}
	slcB, _ := json.Marshal(slcD)
	fmt.Println(string(slcB))

	mapD := map[string]int{"apple": 5, "lettuce": 7}
	mapB, _ := json.Marshal(mapD)
	fmt.Println(string(mapB))

	res1D := &Response1{
		Page:   1,
		Fruits: []string{"apple", "banana", "kiwi"},
	}
	res1B, _ := json.Marshal(res1D)
	pln(string(res1B))

	res2D := &Response2{
		Page:   2,
		Fruits: []string{"apple", "peach", "pear"},
	}
	res2B, _ := json.Marshal(res2D)
	pln(string(res2B))

	byt := []byte(`{"num":6.13,"strs":["a","b"]}`)

	var dat map[string]interface{}

	if err := json.Unmarshal(byt, &dat); err != nil {
		panic(err)
	}
	pln(dat)

	num := dat["num"].(float64)
	pln(num)

	strs := dat["strs"].([]interface{})
	str1 := strs[0].(string)
	pln(str1)

	str := `{"page": 1, "fruits": ["apple", "peach"]}`
	res := Response2{}
	json.Unmarshal([]byte(str), &res)
	fmt.Printf("%#v\n", res)
	pln(res.Fruits[0])

	enc := json.NewEncoder(os.Stdout)
	d := map[string]int{"apple": 5, "lettuce": 7}
	enc.Encode(d)

	dec := json.NewDecoder(strings.NewReader(str))
	res1 := Response2{}
	dec.Decode(&res1)
	pln(res1)
}
