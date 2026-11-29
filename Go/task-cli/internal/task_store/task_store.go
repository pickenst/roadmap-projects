package task_store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
	"uuid"
)

const AUTOINC_LOG = "auto_increment.log"

type TaskStatus string

const BAD_ID = -1

const (
	TaskDone TaskStatus = "done"
	TaskPending TaskStatus = "pending"
	TaskInProgress TaskStatus = "in_progress"
)

type TaskInfo struct {
	Description   string `json:"task"`
	Status string `json:"status"`
}

type Task struct {
	Id int `json:"id"`
	TaskInfo
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type FilteredTask struct {
	Task
	Index int
}

type TaskList []Task

type TaskStore struct {
	Dir string
	FileName string
}

func (t TaskStore) Path() string {
	return t.Dir + "/" + t.FileName;
}

func (t TaskStore) Add(description string) (int, error) {
	id, err := t.autoIncrement();
	if err != nil {
		return BAD_ID, errors.New("Failed to autoincrement ID")
	}
	newtask := Task{
		id,
		TaskInfo{
			description,
			string(TaskPending),
		},
		time.Now().Format("Jan 2, 2006 3:04 PM"),
		time.Now().Format("Jan 2, 2006 3:04 PM"),
	}
	before, err := loadTasks(t.Path())
	if err != nil {
		return BAD_ID, err
	}
	after := append(before, newtask)

	toJson, err := json.Marshal(after)

	if err != nil {
		return BAD_ID, err;
	}
	
	os.WriteFile(t.Path(), toJson, 0644)

	return id, nil;
}

func (t TaskStore) Delete(id uuid.UUID) {

}

func (t TaskStore) SetStatus(id uuid.UUID, s TaskStatus) {

}

func (t TaskStore) Update(id uuid.UUID, d string) {

}

func (t TaskStore) Done() ([]FilteredTask, error){
	tasks, err := loadTasks(t.Path())
	if err != nil {
		return nil, err
	}
	return tasks.filter(TaskDone)
}

func (t TaskStore) Pending() ([]FilteredTask, error){
	tasks, err := loadTasks(t.Path())
	if err != nil {
		return nil, err
	}
	return tasks.filter(TaskPending)
}

func (t TaskStore) InProgress() ([]FilteredTask, error){
	tasks, err := loadTasks(t.Path())
	if err != nil {
		return nil, err
	}
	return tasks.filter(TaskInProgress)
}

func (t TaskStore) All() (TaskList, error) {
	return loadTasks(t.Path())
}

func loadTasks(path string) (TaskList, error) {
	f, err := os.ReadFile(path)
	if err != nil{
		if errors.Is(err, os.ErrNotExist){
			os.Create(path)
			return TaskList{}, nil
		}else{
			return nil, err
		}
	}

	var tasks []Task
	if err := json.Unmarshal(f, &tasks); err != nil {
		return nil, errors.New("Failed to parse JSON data as string")
	}
	return TaskList(tasks), nil
}

func (list TaskList) filter(s TaskStatus) ([]FilteredTask, error) {
	filtered := []FilteredTask{}
	
	for i, t := range(list) {
		if TaskStatus(t.Status) == s {
			filtered = append(filtered, FilteredTask{t, i})
		}
	}
	return filtered, nil;
}

func PrintTaskList(list TaskList) {

}

func PrintFilteredTaskList(list FilteredTask) {

}

func (t TaskStore) autoIncrement() (int, error) {
	filePath := t.Dir + "/" + AUTOINC_LOG;
	f, err := os.ReadFile(filePath)
	var newId int;
	fmt.Println("Checkpoint 1")
	if err != nil {
		fmt.Println("Checkpoint 2")
		if errors.Is(err, os.ErrNotExist) {
			tasks, err := loadTasks(t.Path())
			fmt.Println("Checkpoint 3")
			if err == nil {
				maxId := BAD_ID;
				for _, t := range(tasks){
					maxId = max(maxId, t.Id)
				}
				newId = maxId + 1;
			}else{
				fmt.Println("Checkpoint 4")
				if errors.Is(err, os.ErrNotExist){
					newId = 1;
				}else{
					return BAD_ID, errors.New("Failed to load tasks")
				}
			}
		}else{
			fmt.Println("Checkpoint 5")
			return BAD_ID, errors.New("Failed to read " + AUTOINC_LOG)
		}
	}else{
		fmt.Println("Checkpoint 6")
		newId, err = strconv.Atoi(string(f))
		if err != nil {
			fmt.Println("Checkpoint 7")
			return BAD_ID, errors.New("Failed to read Auto Increment value as integer")
		}
		newId += 1
	}
	
	writedata := []byte(strconv.Itoa(newId));

	err = os.WriteFile(filePath, writedata, 0644)
	fmt.Println("Checkpoint 8")
	if err != nil {
		return BAD_ID, errors.New("Failed to update " + AUTOINC_LOG)
	}
	fmt.Println("Checkpoint 9")
	return newId, nil;
}