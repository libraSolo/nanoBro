package config

import (
	"encoding/json"
	log "github.com/sirupsen/logrus"
	"io/ioutil"
	"os"
	"strconv"
	"strings"
)

func InitLoadCfg(addr string) {
	// 读取基础配置
	loadCfg(addr)
}

func loadCfg(addr string) {
	tmpMap := make(map[string]map[string]map[string]string)

	err := readJSON(addr+"/base.json", &tmpMap)
	if err != nil {
		log.Errorf(" loadXianMoCfg read json err=%s", err.Error())
		return
	}
	// 页签名
	if _, ok := tmpMap["base"]; ok {
		loadBaseCfg(tmpMap["base"])
	}
}

// 打开读取解析JSON文件
func readJSON(name string, js interface{}) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}

	defer f.Close()

	body, err := ioutil.ReadAll(f)
	if err != nil {
		return err
	}

	return json.Unmarshal(body, js)
}

func StringToByte(tStr string) byte {
	tValue, _ := strconv.Atoi(tStr)
	return byte(tValue)
}

func StringToInt8(tStr string) int8 {
	tValue, _ := strconv.Atoi(tStr)
	return int8(tValue)
}
func StringToUint8(tStr string) uint8 {
	tValue, _ := strconv.Atoi(tStr)
	return uint8(tValue)
}

func StringToInt(tStr string) int {
	if tStr == "" {
		return 0
	}
	tValue, _ := strconv.Atoi(tStr)
	return int(tValue)
}

func StringToInt32(tStr string) int32 {
	if tStr == "" {
		return 0
	}
	tValue, _ := strconv.Atoi(tStr)
	return int32(tValue)
}

func StringToUint32(tStr string) uint32 {
	if tStr == "" {
		return 0
	}
	tValue, _ := strconv.Atoi(tStr)
	return uint32(tValue)
}

func StringToInt64(tStr string) int64 {
	tValue, _ := strconv.ParseInt(tStr, 10, 64)
	return tValue
}
func StringToUint64(tStr string) uint64 {
	tValue, _ := strconv.ParseInt(tStr, 10, 64)
	return uint64(tValue)
}

func StringToInt16(tStr string) int16 {
	tValue, _ := strconv.Atoi(tStr)
	return int16(tValue)
}

func StringToUint16(tStr string) uint16 {
	tValue, _ := strconv.Atoi(tStr)
	return uint16(tValue)
}

func StringToFloat32(tStr string) float32 {
	tValue, err := strconv.ParseFloat(tStr, 32)
	if err != nil {
		return 0
	}
	return float32(tValue)
}

func StringToFloat64(tStr string) float64 {
	tValue, err := strconv.ParseFloat(tStr, 32)
	if err != nil {
		return 0
	}
	return tValue
}

func StringToBool(tStr string) bool {
	tValue, _ := strconv.Atoi(tStr)
	return int32(tValue) == 1
}

func StringToIntSlice(tStr string) []int {
	if tStr == "" {
		return make([]int, 0)
	}
	valueStrs := strings.Split(tStr, "|")
	if len(valueStrs) == 0 {
		return make([]int, 0)
	}
	value := make([]int, len(valueStrs))
	for i := 0; i < len(valueStrs); i++ {
		value[i] = StringToInt(valueStrs[i])
	}
	return value
}
