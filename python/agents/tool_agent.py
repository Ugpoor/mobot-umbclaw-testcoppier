from .base_agent import BaseAgent
import os
import subprocess
import platform

class ToolAgent(BaseAgent):
    def __init__(self, mqtt_client):
        super().__init__(mqtt_client)
        self.platform = platform.system()
    
    def process_task(self, task):
        """处理工具任务"""
        action = task.get("action")
        parameters = task.get("parameters", {})
        
        if action == "run_command":
            return self.handle_run_command(parameters)
        elif action == "audio_record":
            return self.handle_audio_record(parameters)
        elif action == "take_screenshot":
            return self.handle_take_screenshot(parameters)
        elif action == "system_info":
            return self.handle_system_info(parameters)
        else:
            return {
                "status": "error",
                "message": f"Unknown action: {action}"
            }
    
    def handle_run_command(self, parameters):
        """执行命令行命令"""
        command = parameters.get("command")
        if not command:
            return {
                "status": "error",
                "message": "Command not provided"
            }
        
        try:
            result = subprocess.run(
                command, 
                shell=True, 
                capture_output=True, 
                text=True
            )
            
            return {
                "status": "success",
                "stdout": result.stdout,
                "stderr": result.stderr,
                "returncode": result.returncode
            }
        except Exception as e:
            return {
                "status": "error",
                "message": str(e)
            }
    
    def handle_audio_record(self, parameters):
        """录音功能"""
        duration = parameters.get("duration", 5)
        output_file = parameters.get("output_file", "recording.wav")
        
        try:
            if self.platform == "Darwin":  # macOS
                command = f"afrecord -t wav -r 44100 -c 2 -d {duration} {output_file}"
            elif self.platform == "Linux":
                command = f"arecord -d {duration} -f cd {output_file}"
            else:  # Windows
                command = f"powershell -Command "& {{{{ New-Object Media.Sound.Recorder -Property @{{Duration='{duration}'}} | Export-Wav -Path '{output_file}' }}}}""
            
            subprocess.run(command, shell=True, capture_output=True)
            
            return {
                "status": "success",
                "message": f"Recording saved to {output_file}"
            }
        except Exception as e:
            return {
                "status": "error",
                "message": str(e)
            }
    
    def handle_take_screenshot(self, parameters):
        """截图功能"""
        output_file = parameters.get("output_file", "screenshot.png")
        
        try:
            if self.platform == "Darwin":  # macOS
                command = f"screencapture {output_file}"
            elif self.platform == "Linux":
                command = f"scrot {output_file}"
            else:  # Windows
                command = f"powershell -Command "& {{{{ Add-Type -AssemblyName System.Windows.Forms; Add-Type -AssemblyName System.Drawing; $screen = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $bitmap = New-Object System.Drawing.Bitmap $screen.Width, $screen.Height; $graphics = [System.Drawing.Graphics]::FromImage($bitmap); $graphics.CopyFromScreen(0, 0, 0, 0, $bitmap.Size); $bitmap.Save('{output_file}', [System.Drawing.Imaging.ImageFormat]::Png) }}}}""
            
            subprocess.run(command, shell=True, capture_output=True)
            
            return {
                "status": "success",
                "message": f"Screenshot saved to {output_file}"
            }
        except Exception as e:
            return {
                "status": "error",
                "message": str(e)
            }
    
    def handle_system_info(self, parameters):
        """获取系统信息"""
        try:
            info = {
                "platform": self.platform,
                "version": platform.version(),
                "architecture": platform.architecture(),
                "machine": platform.machine(),
                "processor": platform.processor(),
                "python_version": platform.python_version()
            }
            
            return {
                "status": "success",
                "info": info
            }
        except Exception as e:
            return {
                "status": "error",
                "message": str(e)
            }
