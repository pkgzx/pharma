package activities

import "context"

func Greeting(ctx context.Context, name string) (string, error){
	return "Hola", nil
}