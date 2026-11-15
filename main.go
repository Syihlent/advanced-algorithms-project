package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

var configFilePath string = "config.json"
var configFileDefaults = map[string]byte{
	"wal_size_MB": 128}
var configs map[string]byte

func checkConfig() {
	// dir := filepath.Dir(configFilePath)

	// errDir := os.MkdirAll(dir, 0666)
	// if errDir != nil {
	// 	fmt.Println("Error caused by creating directory: ", dir)
	// 	fmt.Println(errDir.Error())

	// 	return
	// }

	file, err := os.OpenFile(configFilePath, os.O_RDWR, 0666)
	// file, err := os.Stat(configFileName)

	if err != nil {
		fmt.Println("File '" + configFilePath + "' not found, creating new one")

		data, err1 := json.Marshal(configFileDefaults)

		if err1 != nil {
			fmt.Println("Error caused by converting config defaults to json...")
			fmt.Println(err1.Error())

			file.Close()

			return
		}

		// _, err2 := file.Write(data)

		// if err2 != nil {
		// 	fmt.Println("Error caused by saving config defaults...")
		// 	fmt.Println(err2.Error())

		// 	file.Close()

		// 	return
		// }

		err = os.WriteFile(configFilePath, data, 0666)

		if err != nil {
			fmt.Println("Error caused by saving config defaults...")
			fmt.Println(err.Error())

			file.Close()

			return
		}

		file.Close()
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
}
