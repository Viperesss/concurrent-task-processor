package producer

type Task struct {
	Id  int
	Err error
}

func createTask(taskChannel chan Task, taskNeed int) {
	for i := 1; i <= taskNeed; i++ {
		taska := Task{
			Id: i,
		}
		taskChannel <- taska
	}
	close(taskChannel)
}

func ProducerPool(tasksNeed int) chan Task {
	taskChannel := make(chan Task)

	go createTask(taskChannel, tasksNeed)

	return taskChannel
}
