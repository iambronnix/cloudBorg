package task

import (
	"context"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"time"

	"github.com/docker/go-connections/nat"
	"github.com/google/uuid"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
	
)

//defines states of a given task
type state int

const(
	Pending state = iota
	Scheduled
	Running 
	Completed
	Failed
)

//attributes of a task
type Task struct{
	ID uuid.UUID
	Name string
	State state
	Image string
	Memory int
	Disk int
	ExposedPorts nat.PortSet
	PortBindings map[string]string
	RestartPolicy string
	StartTime time.Time
	FinishTime time.Time
}

//used by a user to track a task
type TaskEvent struct{
	ID uuid.UUID
	State state
	TimeStamp time.Time
	Task Task
}

//describes a task configuration
type Config struct{
	Name string
	AttachedStdin,
	AttachedStdout,
	AttachedStderr bool
	ExposedPorts nat.PortSet
	Cmd  []string
	Image string
	Cpu float64
	Memory int64
	Disk int64
	Env []string
	RestartPolicy string
}

type Docker struct{
	Client *client.Client
	Config Config
}

type DockerResult struct{
	Error error
	Action ,
	ContainerId,
	Result string
}

//Pulls image from Docker registry
//returns DockerResult struct
func (d *Docker)Run()DockerResult{
	ctx := context.Background()
	reader, err := d.Client.ImagePull(ctx,d.Config.Image,client.ImagePullOptions{})
	if err !=nil{
		log.Printf("Error pulling image %s: %v\n", d.Config.Image,err)
		return DockerResult{Error: err}
	}

   if _,err :=io.Copy(os.Stdout,reader);err !=nil{
     log.Printf("%v",err)
     return DockerResult{Error: err}
   }  

   //Contains RestartPolicy defined in Config struct
   rp := container.RestartPolicy{
     Name: container.RestartPolicyMode(d.Config.RestartPolicy),
   }

   //contains resources required by a container
   r := container.Resources{
        Memory: d.Config.Memory,
        NanoCPUs: int64(d.Config.Cpu * math.Pow(10,9)),
   }

   //contains container configuration  details  
   cc := container.Config{
      Image: d.Config.Image,
      Tty: false,
      Env: d.Config.Env,
      
   }
   
   hc := container.HostConfig{
   RestartPolicy: rp,
   Resources: r,
   PublishAllPorts: true,
   
   }

   options := client.ContainerCreateOptions{
      Config: &cc,
      HostConfig:&hc,
   }

   //will configure later log flags
      

   //create a container
   resp, err := d.Client.ContainerCreate(ctx,options)
  if err != nil{
   log.Printf("Error creating container using image %s: %v\n",d.Config.Image,err)
   return DockerResult{Error: err}
  }	

  //start a container
  result, err := d.Client.ContainerStart(ctx,resp.ID,client.ContainerStartOptions{})
  if err != nil{
  log.Printf("Error starting container %s: %v\n",result,err)
  return DockerResult{
  Result: fmt.Sprintf("%v",result),
  Error: err,
  }
  }
 
return DockerResult{ContainerId: resp.ID,Action: "start",Result: fmt.Sprintf("%v",result)}
}

//stops a running
func (d *Docker) Stop(id string)DockerResult{
	log.Printf("Attempting to stop container %v",id)
	ctx := context.Background()
	//send a stop signal
   result,err := d.Client.ContainerStop(ctx,id,client.ContainerStopOptions{})
   if err != nil{
    log.Printf("Error stopping container %s: %v\n",id,result)
    return DockerResult{Error: err}
   }

   //i've set Force to true since removing a running container will always fail unless stopped
   // or should i set a flag 
   result1, err := d.Client.ContainerRemove(ctx,id,client.ContainerRemoveOptions{
          RemoveVolumes: true,
          RemoveLinks: false,
          Force: true,
   })

   if err != nil{
   log.Printf("Error removing container %s: %v\n",id,result1)
   return DockerResult{Error: err}
   }

   return DockerResult{Action: "stop", Result: fmt.Sprintf("%v",result1),Error:nil }
}

