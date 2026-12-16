package yaml

import (
	"github.com/Velocidex/yaml/v2"
)

func Marshal(item interface{}) ([]byte, error) {
	return yaml.Marshal(item)
}
