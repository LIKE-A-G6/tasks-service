package task

type TaskService struct {
	repo TaskRepository
}

func NewTaskService(repo TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) CreateTask(task Task) (Task, error) {
	return s.repo.CreateTask(task)
}

func (s *TaskService) ListTasks() ([]Task, error) {
	return s.repo.ListTasks()
}

func (s *TaskService) UpdateTask(id uint, task Task) (Task, error) {
	return s.repo.UpdateTask(id, task)
}

func (s *TaskService) DeleteTask(id uint) (bool, error) {
	return s.repo.DeleteTask(id)
}

func (s *TaskService) GetTaskByID(id uint) (Task, error) {
	return s.repo.GetTaskByID(id)
}

func (s *TaskService) ListTasksByUser(userID uint) ([]Task, error) {
	return s.repo.ListTasksByUser(userID)
}
