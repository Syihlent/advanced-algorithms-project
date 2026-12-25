package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

var configFilePath string = "config.json"
var configFileDefaults = map[string]byte{
	"wal_size_MB":    128,
	"block_size_KB":  4,
	"block_cache_MB": 16,
}
var configs map[string]byte

func checkConfig() {
	// dir := filepath.Dir(configFilePath)

	// errDir := os.MkdirAll(dir, 0666)
	// if errDir != nil {
	// 	fmt.Println("Error caused by creating directory: ", dir)
	// 	fmt.Println(errDir.Error())

	// 	return
	// }

	file, err := os.OpenFile(configFilePath, os.O_RDWR, 0755)
	// file, err := os.Stat(configFileName)

	if err != nil {
		fmt.Println("File '" + configFilePath + "' not found, creating new one")

		data, err1 := json.Marshal(configFileDefaults)

		if err1 != nil {
			fmt.Println("Error caused by converting config defaults to json...")
			fmt.Println(err1.Error())

			// file.Close()

			return
		}

		// _, err2 := file.Write(data)

		// if err2 != nil {
		// 	fmt.Println("Error caused by saving config defaults...")
		// 	fmt.Println(err2.Error())

		// 	file.Close()

		// 	return
		// }

		err = os.WriteFile(configFilePath, data, 0755)

		if err != nil {
			fmt.Println("Error caused by saving config defaults...")
			fmt.Println(err.Error())

			// file.Close()

			return
		}

		// file.Close()
		return
	}

	bytes, err := io.ReadAll(file)

	if err != nil {
		fmt.Println("Error caused by loading config file...")
		fmt.Println(err.Error())

		file.Close()

		return
	}

	err = json.Unmarshal(bytes, &configs)
	if err != nil {
		fmt.Println("Error caused by converting loaded bytes to json...")
		fmt.Println(err.Error())

		file.Close()

		return
	}

	fmt.Println(configs)

	file.Close()

}

func main() {
	// fmt.Println("Hello World")

	checkConfig()

	// test block
	bm, err := NewBlockManager(4096)
	if err != nil {
		fmt.Println(err)
		return
	}

	block := make([]byte, 4096)
	copy(block, "Hello World")

	if err := bm.WriteBlock("block_test1.bin", 0, block); err != nil {
		fmt.Println(err)
		return
	}

	read, err := bm.ReadBlock("block_test1.bin", 0)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(read[:11]))
}
