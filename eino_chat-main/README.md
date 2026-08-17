# StreamEino Chat Application

StreamEino is a Go-based Eino agent chat application.

## Available Agent Tools

The agent includes DeepSeek Harness-style tools for task management, user interaction, and plan-mode execution:

### 1. `todo_write`
- **Description**: Allows the agent to manage a structured task list (`pending`, `in_progress`, `completed`).
- **Behavior**: Expects full task list replacements. Automatically validates non-empty content and unique tasks.
- **Context Injection**: Dynamically appends the active task list to the model's system prompt on every turn when non-empty.

### 2. `ask_user_question`
- **Description**: Asks the user structured question(s) with optional choices (`label`, `description`) and optional `multi_select`.
- **Architecture**: Separated behind a clean `UserQuestionHandler` interface. The terminal CLI implementation formats numbered choices and supports free-text responses or option numbers.

### 3. `exit_plan_mode` & Plan Mode (`/plan`)
- **Plan Mode**: Toggleable soft plan mode via `/plan` and `/plan off`. Injects plan guidance into the system prompt.
- **`exit_plan_mode` Tool**: Presents a complete markdown plan starting with a `#` heading for user review via `ask_user_question` ("Approve" vs "Keep planning"). Exits plan mode upon user approval.

## CLI Commands
- `/plan [off]` - Enable or disable Plan Mode.
- `/system <text|file.txt>` - Set system prompt.
- `/tools <on [-debug]|off>` - Toggle tool calling.
- `/options` - List all available commands.
