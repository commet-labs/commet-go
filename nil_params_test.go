package commet

import (
	"context"
	"reflect"
	"testing"
)

func TestEveryResourceMethodAcceptsNilParams(t *testing.T) {
	client, _ := newWireServer(t, 200, `{"success":true,"data":{}}`)
	resources := reflect.ValueOf(&client.generatedResources).Elem()
	contextType := reflect.TypeOf((*context.Context)(nil)).Elem()
	methodsCalledWithNilParams := 0

	for fieldIndex := 0; fieldIndex < resources.NumField(); fieldIndex++ {
		resource := resources.Field(fieldIndex)
		resourceName := resources.Type().Field(fieldIndex).Name

		for methodIndex := 0; methodIndex < resource.NumMethod(); methodIndex++ {
			method := resource.Method(methodIndex)
			methodName := resource.Type().Method(methodIndex).Name
			methodType := method.Type()

			var arguments []reflect.Value
			passesNilParams := false
			for argumentIndex := 0; argumentIndex < methodType.NumIn(); argumentIndex++ {
				argumentType := methodType.In(argumentIndex)
				switch {
				case argumentType == contextType:
					arguments = append(arguments, reflect.ValueOf(context.Background()))
				case argumentType.Kind() == reflect.String:
					arguments = append(arguments, reflect.ValueOf("x").Convert(argumentType))
				default:
					passesNilParams = passesNilParams || argumentType.Kind() == reflect.Pointer
					arguments = append(arguments, reflect.Zero(argumentType))
				}
			}
			if !passesNilParams {
				continue
			}
			methodsCalledWithNilParams++

			t.Run(resourceName+"."+methodName, func(t *testing.T) {
				defer func() {
					if recovered := recover(); recovered != nil {
						t.Fatalf("panicked with nil params: %v", recovered)
					}
				}()
				method.Call(arguments)
			})
		}
	}

	if methodsCalledWithNilParams == 0 {
		t.Fatal("no resource method takes params")
	}
}
