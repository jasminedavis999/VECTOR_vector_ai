package main

import (
	"fmt"
	"hash/fnv"
	"os"
)

const logpath = "testlog.txt"

func logerr(err error, comment, function string) {
	errmsg := fmt.Sprintf("\nERROR: <%s> - %s - %s\n", err.Error(), function, comment)
	fmt.Println(errmsg)
	writeFileA(logpath, []byte(errmsg))
}

func writeFileA(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(b)
	return err
}

func FNVHashString(s string) int64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return int64(h.Sum64())
}
