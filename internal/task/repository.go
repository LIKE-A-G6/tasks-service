package task

import "gorm.io/gorm"

type TaskRepository interface {
	CreateTask(task Task) (Task, error)
	ListTasks() ([]Task, error)
	UpdateTask(id uint, task Task) (Task, error)
	DeleteTask(id uint) (bool, error)
	GetTaskByID(id uint) (Task, error)
	ListTasksByUser(userID uint) ([]Task, error)
}

type taskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *taskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) CreateTask(task Task) (Task, error) {
	err := r.db.Create(&task).Error
	return task, err
}

func (r *taskRepository) ListTasks() ([]Task, error) {
	var tasks []Task
	err := r.db.Find(&tasks).Error
	return tasks, err
}

func (r *taskRepository) UpdateTask(id uint, task Task) (Task, error) {
	task.ID = id
	err := r.db.Model(&Task{}).Where("id = ?", id).Updates(task).Error
	if err != nil {
		return Task{}, err
	}
	var updatedTask Task
	err = r.db.First(&updatedTask, id).Error
	return updatedTask, err
}

func (r *taskRepository) DeleteTask(id uint) (bool, error) {
	result := r.db.Delete(&Task{}, id)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *taskRepository) GetTaskByID(id uint) (Task, error) {
	var task Task
	err := r.db.Where("id = ?", id).First(&task).Error
	return task, err
}

func (r *taskRepository) ListTasksByUser(userID uint) ([]Task, error) {
	var tasks []Task
	err := r.db.Where("user_id = ?", userID).Find(&tasks).Error
	return tasks, err
}
