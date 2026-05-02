import json
import time

class BaseAgent:
    def __init__(self, mqtt_client):
        self.mqtt_client = mqtt_client
        self.agent_id = f"agent-{int(time.time() * 1000)}"
    
    def process_task(self, task):
        """处理任务"""
        raise NotImplementedError("Subclasses must implement process_task")
    
    def send_message(self, topic, message):
        """发送消息"""
        self.mqtt_client.publish(topic, message)
    
    def request(self, message):
        """发送请求并等待响应"""
        return self.mqtt_client.request(message)
