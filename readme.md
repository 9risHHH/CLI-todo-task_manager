Features
Add new tasks with a title

List all tasks with their status (completed or pending)

Mark tasks as completed

Delete tasks

Automatically save tasks to a JSON file

Load tasks from a JSON file on startup

Persistent storage between sessions

Prerequisites
Go 1.16 or higher installed on your system

Installation
Clone or download the repository

Navigate to the project directory:

text
cd cli-todo-task
Initialize the Go module:

text
go mod init cli-todo-task
Usage
Run the application:

text
go run main.go
Menu Options
Add a task - Enter a title for your new task

Show all tasks - Display all tasks with their IDs and completion status

Mark task as completed - Mark a task as done by entering its ID

Delete a task - Remove a task by entering its ID

Save tasks - Manually save tasks to the JSON file

Exit - Automatically save and exit the application

Task Status Display
□ - Task is pending (not completed)
☑ - Task is completed
Data Persistence
Tasks are automatically saved to tasks.json in the same directory as the executable. The file is created when you first save or exit the application. On startup, the application automatically loads existing tasks from this file.

Project Structure
text
cli-todo-task/
├── main.go          # Main application code
├── tasks.json       # Persistent storage file (auto-generated)
├── go.mod           # Go module file
└── README.md        # This file
Code Overview
Data Structures
Task - Represents a single task with ID, title, completion status, and creation timestamp

TodoList - Manages a collection of tasks and provides operations for task management

Key Methods
Add(title string) - Creates and adds a new task

List() - Displays all tasks with their status

Complete(id int) error - Marks a task as completed by ID

Delete(id int) error - Removes a task by ID

Save(filename string) error - Persists tasks to a JSON file

Load(filename string) error - Loads tasks from a JSON file

Error Handling
The application includes error handling for:

Invalid task IDs when completing or deleting tasks

Empty task titles when adding new tasks

File operations (save/load)

Invalid menu selections

Example Session
text
=== MENEDGER ZADACH ===
1. Add a task
2. Show all tasks
3. Mark task as completed
4. Delete a task
5. Save tasks
6. Exit
Select action: 1
Enter task title: Buy groceries
Task added

Select action: 2
[ ] 1. Buy groceries

Select action: 3
Enter task ID: 1
Task marked as completed

Select action: 2
[x] 1. Buy groceries
Known Limitations
Tasks cannot be edited after creation (only completed or deleted)

No support for task priorities or due dates

Single user only (no multi-user support)

Tasks are stored in a single JSON file without encryption

Future Enhancements
Potential improvements could include:

Task editing functionality

Priority levels

Due dates and reminders

Categories or tags

Search and filter capabilities

Export/import functionality in other formats

License
This project is open source and available for learning purposes.

Contributing
Feel free to fork and modify this project for your own use. Pull requests with improvements are welcome.

Troubleshooting
Issue: go: cannot find main module
Solution: Run go mod init cli-todo-task in the project directory

Issue: Tasks not persisting between sessions
Solution: Ensure the application has write permissions in the current directory

Issue: Cannot read tasks.json
Solution: Check file permissions and ensure the file is not corrupted (it's a valid JSON file)