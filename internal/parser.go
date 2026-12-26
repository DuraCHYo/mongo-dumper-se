package internal

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type MongoAdmin struct {
	Username string `yaml:"mongo_username"`
	Password string `yaml:"mongo_password"`
	DB       string `yaml:"mongo_db"`
}

type Vars struct {
	MongodPort     int          `yaml:"mongod_port"`
	MongoDBName    string       `yaml:"mongodb_service_name"`
	MongoAdminList []MongoAdmin `yaml:"mongo_admin_list"`
}

type MongoHostsGroup struct {
	Hosts map[string]struct{} `yaml:"hosts"`
	Vars  Vars                `yaml:"vars"`
}

type Children struct {
	MongoHosts MongoHostsGroup `yaml:"mongo_hosts"`
}

type All struct {
	Children Children `yaml:"children"`
}

type Inventory struct {
	All All `yaml:"all"`
}

func ParseYAMLInventory(path string) (*Inventory, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var inv Inventory
	if err := yaml.Unmarshal(data, &inv); err != nil {
		return nil, err
	}
	return &inv, nil
}

func CreateConnectionURI(inventoryFile string) (uri string, mongoDBName string) {
	inv, err := ParseYAMLInventory(inventoryFile)
	if err != nil {
		slog.Error("Failed to parse inventory", "error", err)
		os.Exit(1)
	}

	group := inv.All.Children.MongoHosts

	hostnames := make([]string, 0, len(group.Hosts))
	for name := range group.Hosts {
		hostnames = append(hostnames, name)
	}

	admin := group.Vars.MongoAdminList[0]
	port := strconv.Itoa(group.Vars.MongodPort)
	hostWithPorts := ""
	for _, value := range hostnames {
		hostWithPorts += value + ":" + port + ","
	}
	hostWithPorts = strings.TrimRight(hostWithPorts, ", ")
	connectionString := fmt.Sprintf("mongodb://%s:%s@%s/?retryWrites=true&readPreference=primary&serverSelectionTimeoutMS=5000&connectTimeoutMS=10000&authSource=admin&authMechanism=SCRAM-SHA-256", admin.Username, admin.Password, hostWithPorts)
	return connectionString, group.Vars.MongoDBName
}
