package httpapi

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestJSendSuccessEnvelope(t *testing.T) {
	body := Success(map[string]string{"key": "value"})

	data, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	want := map[string]interface{}{
		"status": "success",
		"data": map[string]interface{}{
			"key": "value",
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestJSendFailEnvelope(t *testing.T) {
	fields := map[string][]string{"salary": {"is required"}}
	body := Fail("validation_error", "validation failed", fields)

	data, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	want := map[string]interface{}{
		"status": "fail",
		"data": map[string]interface{}{
			"code":    "validation_error",
			"message": "validation failed",
			"fields": map[string]interface{}{
				"salary": []interface{}{"is required"},
			},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestJSendErrorEnvelope(t *testing.T) {
	body := Error("internal_error", "an internal server error occurred")

	data, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	want := map[string]interface{}{
		"status":  "error",
		"message": "an internal server error occurred",
		"code":    "internal_error",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}
