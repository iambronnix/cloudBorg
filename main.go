package main

import (
	"cloudBorg/task"
	"fmt"
	"os"
	"time"

	"github.com/moby/moby/client"
)


func main(){
	fmt.Printf("create a test container\n")
	dockerTask, createResult := createContainer()
    if createResult.Error != nil{
    fmt.Printf("%v", createResult.Error)
    os.Exit(1)
    }
    
    //simulate docker rm -f <container-id/name>
     time.Sleep(time.Second * 5)
     fmt.Printf("Stopping container %s\n", createResult.ContainerId)
     _ = stopContainer(dockerTask,createResult.ContainerId)
}

func createContainer()(*task.Docker,*task.DockerResult){
	c := task.Config{
		Name: "test-container-1",
		Image: "postgres:13",
		Env: []string{
			os.Getenv("DB_USER"),
			os.Getenv("DB_PASSWORD"),
			os.Getenv("DB_HOST"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_NAME"),
		},
	}

	dc , _ := client.New(client.FromEnv)
	d := task.Docker{
		Client: dc,
		Config: c,
	}

	result := d.Run()
	if result.Error != nil{
		fmt.Printf("%v\n", result.Error)
		return nil, nil
	}

	fmt.Printf("Container %s is running with config %v\n",result.ContainerId,c)
	return &d,&result
}

func stopContainer(d *task.Docker, id string)*task.DockerResult{
	result := d.Stop(id)
	if result.Error!=nil{
		fmt.Printf("%v\n", result.Error)
		return nil
	}

	fmt.Printf("Container %s has been stopped and removed\n", result.ContainerId)
	return &result
}