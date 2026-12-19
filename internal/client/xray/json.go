package xray

import "encoding/json"

func jsonUnmarshal(data []byte, dest any) error { return json.Unmarshal(data, dest) }
func jsonMarshal(v any) ([]byte, error)         { return json.Marshal(v) }
