from mqtt.client import MQTTClient
from agents.llm_agent import LLMAgent
from agents.tool_agent import ToolAgent
import json
import time

def main():
    # 创建 MQTT 客户端
    mqtt_client = MQTTClient(broker="localhost", port=1883)
    mqtt_client.connect()
    
    # 创建智能体
    llm_agent = LLMAgent(mqtt_client)
    tool_agent = ToolAgent(mqtt_client)
    
    # 注册消息处理函数
    def handle_task(topic, message):
        print(f"Received task: {message}")
        
        # 提取任务信息
        task = message.get("payload", {})
        task_type = task.get("type", "llm")
        
        # 处理任务
        if task_type == "llm":
            result = llm_agent.process_task(task)
        elif task_type == "tool":
            result = tool_agent.process_task(task)
        else:
            result = {
                "status": "error",
                "message": f"Unknown task type: {task_type}"
            }
        
        # 发送结果
        response = {
            "id": f"response-{int(time.time() * 1000)}",
            "type": "response",
            "action": "task_completed",
            "payload": result,
            "metadata": {
                "request_id": message.get("id"),
                "agent_id": llm_agent.agent_id if task_type == "llm" else tool_agent.agent_id
            }
        }
        
        mqtt_client.publish(f"umbclaw/response/{message.get('id')}", response)
        print(f"Task completed: {result}")
    
    # 订阅任务消息
    mqtt_client.subscribe("umbclaw/agent/task", handle_task)
    
    print("Python Agent started")
    
    # 保持运行
    try:
        while True:
            time.sleep(1)
    except KeyboardInterrupt:
        print("Stopping Python Agent...")
        mqtt_client.disconnect()

if __name__ == "__main__":
    main()
