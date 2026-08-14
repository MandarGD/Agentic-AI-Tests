# Python LangChain AI Agent with Gemini

A powerful AI Agent built with **LangChain** and **Google's Gemini model**. This agent can understand natural language queries and use various tools to provide intelligent responses.

## 🚀 Features

- **Gemini Integration**: Uses Google's advanced Gemini model for intelligent responses
- **Tool Integration**: Includes multiple tools (calculator, weather, knowledge base, etc.)
- **Interactive Chat**: Supports both batch queries and interactive chat mode
- **Error Handling**: Robust error handling and validation
- **Extensible**: Easy to add custom tools and modify behavior

## 📋 Prerequisites

- Python 3.8 or higher
- Google API Key (from Google AI Studio)
- pip (Python package manager)

## 🔧 Setup Instructions

### 1. Create Virtual Environment
```bash
python -m venv venv

# Windows
venv\Scripts\activate

# macOS/Linux
source venv/bin/activate
```

### 2. Install Dependencies
```bash
pip install -r requirements.txt
```

### 3. Configure API Key
1. Get your Google API key from [Google AI Studio](https://makersuite.google.com/app/apikey)
2. Open `.env` file and replace `your_google_api_key_here` with your actual key:
```
GOOGLE_API_KEY=sk-...your-key...
```

### 4. Run the Agent
```bash
# Interactive mode
python main.py

# Or import and use in your code
from agent import GeminiAIAgent

agent = GeminiAIAgent()
result = agent.run("What is the weather in Tokyo?")
print(result)
```

## 📁 Project Structure

```
PythonAgent/
├── agent.py              # Main agent implementation
├── tools.py              # Custom tools (calculator, weather, etc.)
├── config.py             # Configuration and settings
├── main.py               # Entry point
├── requirements.txt      # Python dependencies
├── .env                  # API keys (keep confidential)
├── .gitignore           # Git ignore rules
└── README.md            # This file
```

## 🛠️ Available Tools

The agent has access to the following tools:

### 1. **get_current_time**
Returns the current date and time.
```python
Result: 2024-01-15 10:30:45
```

### 2. **calculate**
Safely evaluates mathematical expressions.
```python
calculate("2 ** 8")  # Returns: Result: 256
calculate("sqrt(16)")  # Returns: Result: 4.0
```

### 3. **get_weather_info**
Provides weather information for major cities.
```python
get_weather_info("New York")  # Returns: Weather in New York: 72°F, Partly Cloudy
```

### 4. **search_knowledge_base**
Searches a knowledge base for information.
```python
search_knowledge_base("python")  # Returns information about Python
```

### 5. **format_json**
Formats and validates JSON data.
```python
format_json('{"name":"John","age":30}')  # Returns formatted JSON
```

## 💡 Code Explanation

### Core Components

#### 1. **agent.py** - Main Agent Class
```python
class GeminiAIAgent:
    def __init__(self):
        # Initialize Gemini LLM
        self.llm = ChatGoogleGenerativeAI(...)
        # Define tools
        self.tools = [...]
        # Create agent with prompt
        self.agent = self._create_agent()
```

The `GeminiAIAgent` class encapsulates:
- **LLM Initialization**: Sets up the Gemini model with specified parameters
- **Tool Registration**: Lists all available tools the agent can use
- **Agent Creation**: Uses `create_tool_calling_agent` to enable tool use
- **Agent Executor**: Wraps the agent to handle tool invocations and responses

#### 2. **Tools System**
Tools are defined using `@tool` decorators from LangChain:
```python
@tool
def calculate(expression: str) -> str:
    """Safely evaluate a mathematical expression."""
    # Implementation
```

When the agent needs to:
1. Understand a user's request
2. Determine which tools to use
3. Call the tools with appropriate parameters
4. Process results and generate responses

#### 3. **Prompt Template**
The system prompt guides the agent's behavior:
```python
prompt = ChatPromptTemplate.from_messages([
    ("system", "You are a helpful AI assistant..."),
    ("human", "{input}"),
    MessagesPlaceholder(variable_name="agent_scratchpad"),
])
```

- **System Role**: Defines the agent's personality and guidelines
- **Human Input**: User's query
- **Scratchpad**: Agent's reasoning and tool calls (internal working memory)

#### 4. **Agent Executor**
```python
executor = AgentExecutor(
    agent=agent,
    tools=self.tools,
    verbose=VERBOSE,
    max_iterations=10,
    early_stopping_method="force",
)
```

Manages:
- Iterative loops (think → tool call → observe → think again)
- Tool execution and error handling
- Preventing infinite loops with iteration limits
- Returning final response to user

### Execution Flow

```
User Query
    ↓
Agent (Gemini) Analyzes
    ↓
Decides which tools to use
    ↓
Execute Tools
    ↓
Process Tool Outputs
    ↓
Generate Natural Language Response
    ↓
Return to User
```

## 🎯 Usage Examples

### Batch Mode
```python
from agent import GeminiAIAgent

agent = GeminiAIAgent()

# Single query
result = agent.run("What's 25 * 4?")
print(result["response"])  # Output: Result: 100

# Process JSON
result = agent.run('Format this JSON: {"name":"Alice","age":28}')
print(result["response"])
```

### Interactive Mode
```python
python main.py

# Then type queries:
# You: What is the current time?
# Agent: The current time is 2024-01-15 10:30:45

# You: Tell me about LangChain
# Agent: LangChain is a framework...

# You: exit
# Agent: Goodbye!
```

## 🔐 Security Notes

- **Never commit `.env` file** to version control (it's in .gitignore)
- Keep your API key confidential
- Validate and sanitize user inputs in production
- Use environment variables for sensitive data
- Consider rate limiting for API calls

## 🚀 Advanced Customization

### Add Custom Tools
```python
from langchain_core.tools import tool

@tool
def my_custom_tool(param: str) -> str:
    """Description of what the tool does."""
    return f"Result: {param}"

# Add to agent.py tools list
self.tools.append(my_custom_tool)
```

### Modify Agent Behavior
Edit `config.py` to change:
- Model temperature (randomness)
- Maximum tokens (response length)
- Verbosity level
- Max iterations

### Integration with External APIs
Replace mock implementations in `tools.py` with real API calls:
- Weather API (OpenWeatherMap, WeatherAPI)
- Web search (Google Custom Search, SerpAPI)
- Database queries
- Email sending

## 📚 Resources

- [LangChain Documentation](https://python.langchain.com)
- [Google Gemini API Docs](https://ai.google.dev/tutorials/python_quickstart)
- [LangChain Agents Guide](https://python.langchain.com/docs/modules/agents/)

## 🐛 Troubleshooting

### Error: "GOOGLE_API_KEY not set"
- Ensure `.env` file exists with your API key
- Check that the key is valid and active

### Error: "Tool not found"
- Verify tool is added to `self.tools` list in `GeminiAIAgent`
- Check tool function signature matches expected format

### Agent not using tools
- Check agent logs with `VERBOSE=True` in `.env`
- Verify tool descriptions are clear and helpful

## 📝 License

This project is open source and available under the MIT License.

## 🤝 Contributing

Feel free to extend this agent with:
- More tools and integrations
- Different LLM models
- Database persistence
- Web UI interface
- API server wrapper

---

**Happy coding! 🎉**
