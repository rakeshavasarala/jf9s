package artifactory

import "encoding/json"

func unmarshal(data []byte, dest any) error {
	return json.Unmarshal(data, dest)
}
