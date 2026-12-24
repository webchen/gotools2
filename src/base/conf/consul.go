package conf

import (
	"fmt"
	"log"
	"math/rand"

	"github.com/webchen/gotools2/src/tool/nettool"

	consulapi "github.com/hashicorp/consul/api"
	"github.com/spf13/cast"
)

var consulClient *consulapi.Client

func checkConsul() bool {
	return consulClient != nil
}

// consulSubMap 取 consul 配置下的子配置块。
// 子配置缺失、为 null 或不是对象类型时返回 nil：对 nil map 取值只会得到零值，
// 调用方统一用 cast 读取，避免直接类型断言触发 panic。
func consulSubMap(cnf map[string]any, key string) map[string]any {
	v, ok := cnf[key]
	if !ok || v == nil {
		return nil
	}
	sub, ok := v.(map[string]any)
	if !ok {
		log.Println("consul config error : ", key, " 不是对象类型，按未配置处理")
		return nil
	}
	return sub
}

func initConsulClient() {
	if !checkBaseConfigData() {
		return
	}
	cnf := baseConfigData["consul"]
	if cnf == nil {
		return
	}
	serverList := cast.ToStringSlice(cnf["server"])
	if len(serverList) == 0 {
		log.Println("consul error : server 配置为空")
		return
	}

	consulConfig := consulapi.DefaultConfig()
	consulConfig.Token = cast.ToString(cnf["token"])
	consulConfig.Address = serverList[rand.Intn(len(serverList))]
	client, err := consulapi.NewClient(consulConfig)
	if err != nil {
		log.Println("consul error : ", err)
		return
	}
	consulClient = client
}

func ConsulRegister() {
	if !checkConsul() {
		return
	}
	cnf := baseConfigData["consul"]

	register := consulSubMap(cnf, "register")
	if cast.ToString(register["open"]) != "1" {
		return
	}

	localIP := nettool.GetLocalFirstIPStr()
	registration := new(consulapi.AgentServiceRegistration)
	registration.ID = cast.ToString(register["id"]) + localIP // 服务节点的名称
	registration.Name = cast.ToString(register["name"])       // 服务名称
	registration.Port = cast.ToInt(register["port"])          // 服务端口
	registration.Tags = cast.ToStringSlice(register["tags"])  // tag，可以为空
	registration.Address = localIP                            // 服务 IP

	if check := consulSubMap(cnf, "check"); cast.ToString(check["open"]) == "1" {
		checkPort := cast.ToInt(check["port"])
		registration.Check = &consulapi.AgentServiceCheck{ // 健康检查
			HTTP:                           fmt.Sprintf("http://%s:%d%s", registration.Address, checkPort, "/"),
			Timeout:                        cast.ToString(check["timeout"]),
			Interval:                       cast.ToString(check["interval"]),                       // 健康检查间隔
			DeregisterCriticalServiceAfter: cast.ToString(check["deregisterCriticalServiceAfter"]), //check失败后30秒删除本服务，注销时间，相当于过期时间
			// GRPC:     fmt.Sprintf("%v:%v/%v", IP, r.Port, r.Service),// grpc 支持，执行健康检查的地址，service 会传到 Health.Check 函数中
		}
	}

	if err := consulClient.Agent().ServiceRegister(registration); err != nil {
		log.Println("register server error : ", err)
	}
}
