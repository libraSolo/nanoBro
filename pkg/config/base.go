package config

import "strings"

var BaseConfMap map[int32]*BaseConf

type BaseConf struct {
	Id         int32
	Season     string
	ServerList []int32
}

func loadBaseCfg(cfg map[string]map[string]string) {
	BaseConfMap = make(map[int32]*BaseConf)
	for id, info := range cfg {
		conf := &BaseConf{
			Id:         StringToInt32(id),
			Season:     info["season"],
			ServerList: make([]int32, 0),
		}
		for _, server := range strings.Split(info["ServerList"], ",") {
			conf.ServerList = append(conf.ServerList, StringToInt32(server))
		}
		BaseConfMap[conf.Id] = conf
	}

}

func GetConfById(id int32) (BaseConf, bool) {
	conf, ok := BaseConfMap[id]
	return *conf, ok
}
