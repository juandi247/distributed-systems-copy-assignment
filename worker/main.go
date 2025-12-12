package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-zookeeper/zk"
)

const (
	ROOT_PATH= "/chambeadores"
	NUMBER_WORKERS = 3
	ODYSSEY_FILE   = "odyssey.txt"
)



func main() {

	conn, _, err := zk.Connect([]string{"zk-cs:2181"}, time.Second*10)
	if err != nil {
		panic("error connecting to zookeper"+ err.Error())

	}

	defer conn.Close()



	createRootPath(conn)

	path, err := conn.Create(ROOT_PATH+"/worker", []byte{}, zk.FlagEphemeralSequential, zk.WorldACL(zk.PermAll))

	if err != nil {
		panic("error creating worker on zookeper"+ err.Error())
	}

	fmt.Println("PATH QUE NOS DIO: ", path)

	// wait for the children
	children, _, cWatch, err := conn.ChildrenW(ROOT_PATH)

	done:=false
	for !done{
		select{
			case <-cWatch:
				if len(children)==NUMBER_WORKERS{
					done=true
				}else{

				}
			case <-time.After(time.Second*1):
				fmt.Println("Number of workers not enough :( waiting 2 seconds")
				fmt.Println("CHILDREN", children)
				fmt.Println("LENGTH", len(children))
			}
	}
	

	fmt.Println("WORKERS ENOUGH")

	workerId:= strings.SplitAfter(path, "/")
	idx := searchChildIdx(children, workerId[2])

	fileInfo, err := os.Stat(ODYSSEY_FILE)
	if err != nil {
		panic("our file couldnt be opened so its an assertion: " + err.Error())
	}

	
	// TODO: check size of chunk, if we are the last chunk we should read til the last byte and not the chunk itself, but okay
	chunkSize := fileInfo.Size() / NUMBER_WORKERS

	start, end := calculateChunk(idx, fileInfo.Size(), chunkSize)

	content, err := os.ReadFile(ODYSSEY_FILE)
	

	freqMAP := countCharacters(start, end, content)

	fmt.Println("FREQ MAP", freqMAP)

	/*
	TODO NEXT STEPS: 
	SERIALIZE the content of the MAP. IMPORTANT (protobuffs???? we can do it with to arrays or idk)
	Create a node again into a new path and upload the serialize content into the byte array

	
	Get all the data from each path of the new (we could obtain just the two form the other arrays, a for comparing)
	conn.Get()


	BUILD THE ALGORITHM

	Syncronize again to send the data. OPTIONAL(?)
	USE THE API
	

	USE ALSO The env variable for the dockerfile
	*/
	
	


}

func createRootPath(conn *zk.Conn){
	exists, _ ,err:= conn.Exists(ROOT_PATH)
	if err!=nil{
		panic("Error searching for the root path: "+ err.Error())
	}
	if !exists{
		_ , err:= conn.Create(ROOT_PATH, []byte{}, 0, zk.WorldACL(zk.PermAll))
		if err!=nil{
			panic("Root path not created" + err.Error())
		}
	}
	
}
func searchChildIdx(children []string, workerId string) int {
	fmt.Println("children: ", children)
	fmt.Println("workerId: ", workerId)
	for i, v := range children {
		fmt.Printf("comparison entre valor actual: %s  workerId: %s  \n", v, workerId)
		if v == workerId {
			fmt.Println("COMPARISON HECHA")
			return i
		}
	}
	panic("This is not suposed to happen")
}


func calculateChunk(idx int, size int64, chunkSize int64) (int64, int64) {

	start := int64(idx) * chunkSize
	
	var end int64
	if idx == NUMBER_WORKERS-1 {
		// the end number should be the LAST byte
		end = size
		return start, end
	}

	end = int64(idx) + 1*chunkSize
	return start, end
}

func countCharacters(start, end int64, content []byte) map[byte]int {

	freq := make(map[byte]int)

	for i := start; i < end; i++ {
		freq[content[i]]++
	}

	return freq
}
