"""
Configuration module for the LangChain Gemini AI Agent.
Handles environment variables and settings.
"""

import os
from dotenv import load_dotenv

# Load environment variables from .env file
load_dotenv()

# Google Gemini API Configuration
GOOGLE_API_KEY = os.getenv("GOOGLE_API_KEY")
if not GOOGLE_API_KEY:
    raise ValueError("GOOGLE_API_KEY environment variable is not set. Please add it to .env file.")

# Model Configuration
MODEL_NAME = "gemini-3.6-flash"  # or "gemini-1.5-pro" for latest version
TEMPERATURE = 0.7  # Controls randomness (0-1)
MAX_TOKENS = 1024  # Maximum tokens in response

# Agent Settings
VERBOSE = os.getenv("VERBOSE", "True").lower() == "true"
