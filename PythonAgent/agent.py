"""
Main LangChain Gemini AI Agent module.
Implements the agent logic with tools and prompting.
"""

from langchain_google_genai import ChatGoogleGenerativeAI
from langchain.agents import create_agent
from tools import (
    get_current_time, calculate, get_weather_info, 
    search_knowledge_base, format_json
)
from config import MODEL_NAME, TEMPERATURE, MAX_TOKENS, VERBOSE


class GeminiAIAgent:
    """
    A LangChain-based AI Agent powered by Google's Gemini model.
    
    This agent can:
    - Process natural language queries
    - Use tools to gather information and perform tasks
    - Maintain context across interactions
    """
    
    def __init__(self):
        """Initialize the Gemini AI Agent."""
        # Initialize the Gemini model
        self.llm = ChatGoogleGenerativeAI(
            model=MODEL_NAME,
            temperature=TEMPERATURE,
            max_tokens=MAX_TOKENS,
        )
        
        # Define available tools
        self.tools = [
            get_current_time,
            calculate,
            get_weather_info,
            search_knowledge_base,
            format_json,
        ]
        
        # Create the system prompt
        self.system_prompt = """You are a helpful AI assistant powered by Google Gemini. 
        You have access to various tools to help answer questions and complete tasks.
        
        When responding:
        1. Use tools when appropriate to gather information
        2. Provide clear and concise answers
        3. Explain your reasoning when using tools
        4. Be honest about limitations
        
        Current time and date will be provided by tools when needed."""
        
        # Create the agent
        self.agent = self._create_agent()
    
    def _create_agent(self):
        """Create and configure the agent using the LangChain 1.x API."""
        return create_agent(
            model=self.llm,
            tools=self.tools,
            system_prompt=self.system_prompt,
        )
    
    def run(self, query: str) -> dict:
        """
        Run the agent with a user query.
        
        Args:
            query: The user's input/question
        
        Returns:
            Dictionary containing the result and metadata
        """
        try:
            result = self.agent.invoke({
                "messages": [{"role": "user", "content": query}]
            })
            messages = result.get("messages", [])
            response = messages[-1].content if messages else "No response generated"
            return {
                "success": True,
                "query": query,
                "response": response,
                "metadata": {
                    "model": MODEL_NAME,
                    "tool_calls": sum(
                        len(getattr(message, "tool_calls", []))
                        for message in messages
                    ),
                }
            }
        except Exception as e:
            return {
                "success": False,
                "query": query,
                "error": str(e),
                "response": None,
            }
    
    def chat(self):
        """Interactive chat mode where users can ask multiple questions."""
        print("\n" + "="*60)
        print("Gemini AI Agent - Interactive Mode")
        print("="*60)
        print("Type 'exit' to quit\n")
        
        while True:
            try:
                user_input = input("You: ").strip()
                
                if user_input.lower() in ['exit', 'quit', 'bye']:
                    print("Agent: Goodbye! Have a great day!")
                    break
                
                if not user_input:
                    continue
                
                result = self.run(user_input)
                
                if result["success"]:
                    print(f"\nAgent: {result['response']}\n")
                else:
                    print(f"\nAgent: Sorry, an error occurred: {result['error']}\n")
                    
            except KeyboardInterrupt:
                print("\n\nAgent: Goodbye!")
                break
            except Exception as e:
                print(f"\nAgent: An unexpected error occurred: {str(e)}\n")


def main():
    """Main entry point - demonstrates agent usage."""
    print("Initializing Gemini AI Agent...")
    agent = GeminiAIAgent()
    
    # Example queries
    example_queries = [
        "What is the current time?",
        "What is the weather in New York?",
        "Calculate 156 * 23",
        "Tell me about LangChain",
    ]
    
    print("\n" + "="*60)
    print("Running Example Queries")
    print("="*60)
    
    for query in example_queries:
        print(f"\nQuery: {query}")
        result = agent.run(query)
        if result["success"]:
            print(f"Response: {result['response']}")
        else:
            print(f"Error: {result['error']}")
    
    # Start interactive mode
    print("\n")
    agent.chat()


if __name__ == "__main__":
    main()
