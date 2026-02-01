package main

import "strings"

func cleanInput(text string) []string {

	strArr := []string{}

	for _, str := range strings.Split(strings.TrimSpace(text), " ") {
		strArr = append(strArr, strings.ToLower(strings.TrimSpace(str)))
	}

	return strArr
}
