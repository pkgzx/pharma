package activities

import "context"

func Greeting(ctx context.Context, name string) (string, error){
	result := "Hola " + name
	return result, nil
}