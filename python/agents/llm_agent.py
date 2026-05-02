from .base_agent import BaseAgent
import openai
import os
from dotenv import load_dotenv

class LLMAgent(BaseAgent):
    def __init__(self, mqtt_client):
        super().__init__(mqtt_client)
        load_dotenv()
        self.api_key = os.getenv("OPENAI_API_KEY")
        if self.api_key:
            openai.api_key = self.api_key
    
    def process_task(self, task):
        """处理 LLM 任务"""
        action = task.get("action")
        parameters = task.get("parameters", {})
        
        if action == "chat":
            return self.handle_chat(parameters)
        elif action == "completion":
            return self.handle_completion(parameters)
        else:
            return {
                "status": "error",
                "message": f"Unknown action: {action}"
            }
    
    def handle_chat(self, parameters):
        """处理聊天任务"""
        if not self.api_key:
            return {
                "status": "error",
                "message": "OpenAI API key not set"
            }
        
        try:
            response = openai.chat.completions.create(
                model=parameters.get("model", "gpt-3.5-turbo"),
                messages=parameters.get("messages", []),
                temperature=parameters.get("temperature", 0.7),
                max_tokens=parameters.get("max_tokens", 1000)
            )
            
            return {
                "status": "success",
                "content": response.choices[0].message.content
            }
        except Exception as e:
            return {
                "status": "error",
                "message": str(e)
            }
    
    def handle_completion(self, parameters):
        """处理文本完成任务"""
        if not self.api_key:
            return {
                "status": "error",
                "message": "OpenAI API key not set"
            }
        
        try:
            response = openai.completions.create(
                model=parameters.get("model", "gpt-3.5-turbo-instruct"),
                prompt=parameters.get("prompt", ""),
                temperature=parameters.get("temperature", 0.7),
                max_tokens=parameters.get("max_tokens", 1000)
            )
            
            return {
                "status": "success",
                "content": response.choices[0].text
            }
        except Exception as e:
            return {
                "status": "error",
                "message": str(e)
            }
