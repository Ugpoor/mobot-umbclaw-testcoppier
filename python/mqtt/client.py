import paho.mqtt.client as mqtt
import json
import time
import threading

class MQTTClient:
    def __init__(self, broker="localhost", port=1883):
        self.broker = broker
        self.port = port
        self.client = mqtt.Client()
        self.topic_map = {}
        self.response_map = {}
        self.lock = threading.Lock()
        
    def connect(self):
        """连接到 MQTT 代理"""
        self.client.on_connect = self.on_connect
        self.client.on_message = self.on_message
        self.client.connect(self.broker, self.port, 60)
        self.client.loop_start()
        time.sleep(1)  # 等待连接建立
    
    def disconnect(self):
        """断开与 MQTT 代理的连接"""
        self.client.loop_stop()
        self.client.disconnect()
    
    def on_connect(self, client, userdata, flags, rc):
        """连接回调"""
        if rc == 0:
            print("Connected to MQTT broker")
        else:
            print(f"Connection failed with code {rc}")
    
    def on_message(self, client, userdata, msg):
        """消息回调"""
        topic = msg.topic
        payload = msg.payload.decode()
        
        try:
            message = json.loads(payload)
        except json.JSONDecodeError as e:
            print(f"Error decoding message: {e}")
            return
        
        # 处理响应消息
        if topic.startswith("umbclaw/response/"):
            request_id = topic.split("/")[-1]
            with self.lock:
                if request_id in self.response_map:
                    self.response_map[request_id] = message
        # 处理其他消息
        elif topic in self.topic_map:
            self.topic_map[topic](topic, message)
    
    def publish(self, topic, message):
        """发布消息"""
        payload = json.dumps(message)
        self.client.publish(topic, payload)
    
    def subscribe(self, topic, handler):
        """订阅消息"""
        self.topic_map[topic] = handler
        self.client.subscribe(topic)
    
    def request(self, message, timeout=5):
        """发送请求并等待响应"""
        request_id = message.get("id", str(int(time.time() * 1000)))
        message["id"] = request_id
        
        # 准备响应通道
        response_topic = f"umbclaw/response/{request_id}"
        
        # 发送请求
        self.publish("umbclaw/request", message)
        
        # 等待响应
        start_time = time.time()
        while time.time() - start_time < timeout:
            with self.lock:
                if request_id in self.response_map:
                    response = self.response_map[request_id]
                    del self.response_map[request_id]
                    return response
            time.sleep(0.1)
        
        raise TimeoutError("Request timeout")
