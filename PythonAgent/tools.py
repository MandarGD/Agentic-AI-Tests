"""
Custom tools module for the LangChain Gemini AI Agent.
Defines reusable tools that the agent can call.
"""

from langchain_core.tools import tool
from datetime import datetime
import json


@tool
def get_current_time() -> str:
    """Get the current date and time."""
    return datetime.now().strftime("%Y-%m-%d %H:%M:%S")


@tool
def calculate(expression: str) -> str:
    """
    Safely evaluate a mathematical expression.
    
    Args:
        expression: A mathematical expression (e.g., "2 + 2" or "sqrt(16)")
    
    Returns:
        The result of the calculation
    """
    try:
        # Only allow safe operations
        allowed_names = {
            "abs": abs, "round": round, "sum": sum, "min": min, "max": max,
            "pow": pow, "sqrt": lambda x: x ** 0.5
        }
        result = eval(expression, {"__builtins__": {}}, allowed_names)
        return f"Result: {result}"
    except Exception as e:
        return f"Error: {str(e)}"


@tool
def get_weather_info(city: str) -> str:
    """
    Get weather information for a city.
    (Mock implementation - replace with real API in production)
    
    Args:
        city: Name of the city
    
    Returns:
        Weather information
    """
    # Mock weather data
    weather_data = {
        "New York": "72°F, Partly Cloudy",
        "London": "59°F, Rainy",
        "Tokyo": "77°F, Sunny",
        "Paris": "68°F, Cloudy",
    }
    
    weather = weather_data.get(city, f"Weather data not available for {city}")
    return f"Weather in {city}: {weather}"


@tool
def search_knowledge_base(query: str) -> str:
    """
    Search a knowledge base for information.
    (Mock implementation - replace with real database in production)
    
    Args:
        query: Search query
    
    Returns:
        Relevant information from knowledge base
    """
    # Mock knowledge base
    knowledge_base = {
        "python": "Python is a high-level programming language known for simplicity and readability.",
        "langchain": "LangChain is a framework for developing applications with large language models.",
        "gemini": "Gemini is Google's advanced AI model supporting multimodal inputs.",
    }
    
    for key, value in knowledge_base.items():
        if key.lower() in query.lower():
            return value
    
    return f"No information found for: {query}"


@tool
def format_json(data_str: str) -> str:
    """
    Format and validate JSON data.
    
    Args:
        data_str: JSON string to format
    
    Returns:
        Formatted JSON
    """
    try:
        parsed = json.loads(data_str)
        formatted = json.dumps(parsed, indent=2)
        return formatted
    except json.JSONDecodeError as e:
        return f"Invalid JSON: {str(e)}"
