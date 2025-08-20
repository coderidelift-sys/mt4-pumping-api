package mt

import (
	"fmt"
	"log"
	"mtmanapi"

	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/config"
)

var (
	factory              = mtmanapi.NewCManagerFactory()
	isFactoryInitialized = false
	version              = combineUint16s(mtmanapi.ManAPIProgramBuild, mtmanapi.ManAPIProgramVersion)
)

func combineUint16s(a, b int) int {
	return int(uint32(a) | uint32(b)<<16)
}

// CreateManager initializes and returns a new MT4 manager instance.
func CreateManager() (mtmanapi.CManagerInterface, error) {
	if !isFactoryInitialized {
		factory.Init()
		if factory.IsValid() == 0 {
			return nil, fmt.Errorf("failed to load mtmanapi DLL")
		}
		if factory.WinsockStartup() != mtmanapi.RET_OK {
			return nil, fmt.Errorf("failed to initialize WinsockStartup")
		}
		isFactoryInitialized = true
	}

	mtapi := factory.Create(version)
	if mtapi == nil {
		return nil, fmt.Errorf("failed to create manager interface")
	}

	return mtapi, nil
}

// ConnectAndLogin handles connection and login to the MT4 server.
func ConnectAndLogin(cfg *config.Config) (mtmanapi.CManagerInterface, error) {
	mtApi, err := CreateManager()
	if err != nil {
		return nil, fmt.Errorf("error creating MT4 manager: %v", err) // lowercase
	}

	// Connect to the MT4 server
	if errno := mtApi.Connect(cfg.Server); errno != mtmanapi.RET_OK {
		return nil, fmt.Errorf("mt4 connection failed: %d %s", errno, mtApi.ErrorDescription(errno)) // lowercase
	}
	log.Println("✅ Connected to MT4")

	// Login to the MT4 account
	if errno := mtApi.Login(cfg.Login, cfg.Password); errno != mtmanapi.RET_OK {
		return nil, fmt.Errorf("login failed: %d %s", errno, mtApi.ErrorDescription(errno)) // lowercase
	}
	log.Println("✅ Logged into MT4")

	return mtApi, nil
}
