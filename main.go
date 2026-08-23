package main

import (
	"fmt"
	"time"
	"bufio"
	"strings"
	"encoding/json"
	"os"
)


type Task struct {
	ID int
	Title string
	Completed bool
	CreatedAt time.Time
}

type TodoList struct {
	Tasks []Task
	nextID int 
}

func (t *TodoList) Add(title string) {
	task := Task {
		ID: t.nextID,
		Title: title,
		Completed: false,
		CreatedAt: time.Now(),
	}
	t.Tasks = append(t.Tasks, task)
	t.nextID++
	fmt.Println("Задача записана")
}

func (t *TodoList) List() {
	if len(t.Tasks) == 0{
		fmt.Println("Задач нет")
		return
	}
	for _, task := range t.Tasks {
		status := "[ ]"
		if task.Completed {
			status = "[x]"
		}
		fmt.Printf("%s %d. %s\n", status, task.ID, task.Title)
	}
}

func (t *TodoList) Complete(id int) error {
	for i := range t.Tasks {
		if t.Tasks[i].ID == id {
			t.Tasks[i].Completed = true
			return nil
		}
	}
	return fmt.Errorf("задача с id %d не найдена", id)
}

func (t *TodoList) Delete(id int) error {
	for i, task := range t.Tasks {
		if task.ID == id {
			t.Tasks = append(t.Tasks[:i], t.Tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("задача с id %d не найдена", id)
}

func (t *TodoList) Save(filename string) error {
	data, err := json.MarshalIndent(t, "", "  ")
	if err !=  nil {
		return err
	}
	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return err
	}
	fmt.Println("задачи сохранены в файл", filename)
	return nil
}

func (t *TodoList) Load(filename string) error {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return fmt.Errorf("файл %s не найден", filename)
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, t)
	if err != nil {
		return err
	}
	fmt.Println("задачи загружены из файла", filename)
	return nil
}

func main() {
	todo := &TodoList{
		Tasks: []Task{},
		nextID: 1,
	}
	err := todo.Load("tasks.json")
	if err != nil {
		fmt.Println("нет сохраненных задач. начинаем сначала")
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== МЕНЕДЖЕР ЗАДАЧ ===")
		fmt.Println("1. Добавить задачу")
		fmt.Println("2. Показать все задачи")
		fmt.Println("3. Отметитьт задачу как выполненную")
		fmt.Println("4. Удалить задачу")
		fmt.Println("5. Сохранить задачи")
		fmt.Println("6. Выйти")
		fmt.Print("Выберите действие:")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())
		switch choice {
		case "1":
			fmt.Print("Введите название задачи: ")
			scanner.Scan()
			title := strings.TrimSpace(scanner.Text())
			if title == ""{
				fmt.Println("Название не может быть пустым")
				continue
			}
			todo.Add(title)
		case "2":
			todo.List()
		case "3":
			fmt.Print("Введите ID задачи: ")
			scanner.Scan()
			var id int
			fmt.Sscanf(scanner.Text(), "%d", &id)
			err := todo.Complete(id)
			if err != nil {
				fmt.Println("Ошибка: ", err)
			} else {
				fmt.Println("Задача отмечена как выполненная")
			}
		case "4":
			fmt.Print("Введите ID задачи для удаления:")
			scanner.Scan()
			var id int
			fmt.Sscanf(scanner.Text(), "%d", &id)
			err := todo.Delete(id)
			if err != nil {
				fmt.Println("Ошибка: ", err)
			} else {
				fmt.Println("Задача удалена")
			}
		case "5":
			err := todo.Save("tasks.json")
			if err != nil {
				fmt.Println("Ошибка при сохранении", err)
			} else {
				fmt.Println("Задачи сохранены")
			}
		case "6":
			fmt.Println("Сохраняем задачи...")
			todo.Save("tasks.json")
			fmt.Println("Задачи сохранены")
			return
		default:
			fmt.Println("Неверно выбран номер. Попробуйте снова")
		}
	}
}