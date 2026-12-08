package main

import "fmt"

type Parameter struct{
	seed 	[]byte
	start	int
	length 	int
}

func (param Parameter) extendString() []byte {
	extendedStr := make([]byte, len(param.seed), param.start+param.length)
	copy(extendedStr, param.seed)
	for i := 0; len(extendedStr) < param.start+param.length; i++ {
		for j := 2*i; j >= i; j-- {
			extendedStr = append(extendedStr, extendedStr[j])
		}
	}
	return extendedStr
}

func (param Parameter) findPassword(extendedStr []byte) []byte {
	return extendedStr[param.start-1:param.start+param.length-1]
}

func main() {
	param := Parameter{
		seed: []byte("qwdbpkgr"),
		start: 1614,
		length: 16,
	}

	extendedStr := param.extendString()
	fmt.Println(string(param.findPassword(extendedStr)))
}
