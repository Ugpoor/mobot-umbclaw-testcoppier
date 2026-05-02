package cli

import (
	"fmt"

	"github.com/openclaw/mobot/internal/i18n"
)

func sel(value, target string) string {
	if value == target {
		return " selected"
	}
	return ""
}

type AgentSettings struct {
	ID         string
	Alias      string
	Model      string
	Workspace  string
	Timeout    int
	SoulName   string
	SoulEmoji  string
	Skills     string
	SecretSkills string
	AllowDirs  string
	DenyDirs   string
}

func generateAgentSettingsComponent(t i18n.Translations, agent AgentSettings, index int) string {
	return fmt.Sprintf(`<div class="config-card mt-3">
		<h3>%s %d</h3>
		<input type="hidden" name="agentId_%d" value="%s">
		<div class="form-group">
			<span class="label-title">%s</span>
			<span class="label-help">%s</span>
			<input type="text" class="form-control" id="agentAlias_%d" name="agentAlias_%d" value="%s" placeholder="%s">
		</div>
		<div class="form-group">
			<span class="label-title">%s</span>
			<span class="label-help">%s</span>
			<input type="text" class="form-control" id="agentModel_%d" name="agentModel_%d" value="%s" placeholder="gpt-4o">
		</div>
		<div class="form-group">
			<span class="label-title">%s</span>
			<span class="label-help">%s</span>
			<input type="text" class="form-control" id="agentWorkspace_%d" name="agentWorkspace_%d" value="%s" placeholder="./workspace">
		</div>
		<div class="form-group">
			<span class="label-title">%s</span>
			<span class="label-help">%s</span>
			<input type="number" class="form-control" id="agentTimeout_%d" name="agentTimeout_%d" value="%d" min="1" max="3600">
		</div>
	</div>`,
		t.AgentsConfiguration,
		index+1,
		index,
		agent.ID,
		t.AgentsDefaultsModel,
		t.HelpAgentsDefaultsModel,
		index,
		index,
		agent.Alias,
		t.AgentsDefaultsWorkspace,
		t.AgentsDefaultsModel,
		t.HelpAgentsDefaultsModel,
		index,
		index,
		agent.Model,
		t.AgentsDefaultsWorkspace,
		t.HelpAgentsDefaultsWorkspace,
		index,
		index,
		agent.Workspace,
		t.AgentsDefaultsTimeout,
		t.HelpAgentsDefaultsTimeout,
		index,
		index,
		agent.Timeout,
	)
}

func generateConfigPage(lang string, t i18n.Translations, agents []AgentSettings) string {
	defaultAgents := []AgentSettings{
		{ID: "main", Alias: "主代理", Model: "gpt-4o", Workspace: "./workspace", Timeout: 300},
		{ID: "secondary", Alias: "副代理", Model: "gpt-4o", Workspace: "./workspace", Timeout: 300},
	}
	
	if len(agents) == 0 {
		agents = defaultAgents
	}
	
	llmTab := generateLLMTab(t)
	storageTab := generateStorageTab(t)
	loggingTab := generateLoggingTab(t)
	channelsTab := generateChannelsTab(t)
	skillsTab := generateSkillsTab(t)
	pluginsTab := generatePluginsTab(t)
	agentsTab := generateAgentsTab(t, agents)
	schedulerTab := generateSchedulerTab(t)

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>%s</title>
	<link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
	<style>
		body { background-color: #0d1117; color: #c9d1d9; }
		.tab-content { background-color: #161b22; border-radius: 0 0 12px 12px; border: 1px solid #30363d; border-top: none; padding: 20px; }
		.nav-tabs { background-color: #161b22; border-bottom: 1px solid #30363d; }
		.nav-tabs .nav-link { color: #8b949e; border: none; border-radius: 8px 8px 0 0; padding: 10px 15px; }
		.nav-tabs .nav-link.active { color: #58a6ff; background-color: #0d1117; border-bottom: 2px solid #58a6ff; }
		.config-card { background-color: #161b22; border: 1px solid #30363d; border-radius: 12px; padding: 20px; margin-bottom: 20px; }
		.form-group { margin-bottom: 20px; }
		.label-title { display: block; font-weight: 600; color: #c9d1d9; margin-bottom: 5px; }
		.label-help { display: block; font-size: 12px; color: #8b949e; margin-bottom: 8px; }
		.form-control, .form-select { background-color: #0d1117; border: 1px solid #30363d; color: #c9d1d9; border-radius: 6px; }
		.form-control:focus, .form-select:focus { border-color: #58a6ff; box-shadow: 0 0 0 3px rgba(88, 166, 255, 0.15); }
		.toggle-switch { position: relative; display: inline-block; width: 60px; height: 34px; }
		.toggle-switch input { opacity: 0; width: 0; height: 0; }
		.slider { position: absolute; cursor: pointer; top: 0; left: 0; right: 0; bottom: 0; background-color: #30363d; transition: .4s; border-radius: 34px; }
		.slider:before { position: absolute; content: ""; height: 26px; width: 26px; left: 4px; bottom: 4px; background-color: #8b949e; transition: .4s; border-radius: 50%; }
		input:checked + .slider { background-color: #58a6ff; }
		input:focus + .slider { box-shadow: 0 0 1px #58a6ff; }
		input:checked + .slider:before { transform: translateX(26px); background-color: white; }
		.btn-primary { background-color: #58a6ff; border-color: #58a6ff; }
		.btn-primary:hover { background-color: #4895e0; border-color: #4895e0; }
	</style>
</head>
<body>
	<div class="container mt-5">
		<h1 class="text-center mb-4">%s</h1>
		<ul class="nav nav-tabs" id="configTabs" role="tablist">
			<li class="nav-item" role="presentation"><button class="nav-link active" id="llm-tab" data-bs-toggle="tab" data-bs-target="#llm" type="button" role="tab">%s</button></li>
			<li class="nav-item" role="presentation"><button class="nav-link" id="storage-tab" data-bs-toggle="tab" data-bs-target="#storage" type="button" role="tab">%s</button></li>
			<li class="nav-item" role="presentation"><button class="nav-link" id="logging-tab" data-bs-toggle="tab" data-bs-target="#logging" type="button" role="tab">%s</button></li>
			<li class="nav-item" role="presentation"><button class="nav-link" id="channels-tab" data-bs-toggle="tab" data-bs-target="#channels" type="button" role="tab">%s</button></li>
			<li class="nav-item" role="presentation"><button class="nav-link" id="skills-tab" data-bs-toggle="tab" data-bs-target="#skills" type="button" role="tab">%s</button></li>
			<li class="nav-item" role="presentation"><button class="nav-link" id="plugins-tab" data-bs-toggle="tab" data-bs-target="#plugins" type="button" role="tab">%s</button></li>
			<li class="nav-item" role="presentation"><button class="nav-link" id="agents-tab" data-bs-toggle="tab" data-bs-target="#agents" type="button" role="tab">%s</button></li>
			<li class="nav-item" role="presentation"><button class="nav-link" id="scheduler-tab" data-bs-toggle="tab" data-bs-target="#scheduler" type="button" role="tab">%s</button></li>
		</ul>
		<div class="tab-content" id="configTabsContent">
			%s
			%s
			%s
			%s
			%s
			%s
			%s
			%s
		</div>
		<div class="text-center mt-4">
			<button type="button" class="btn btn-primary" onclick="saveConfig()">%s</button>
		</div>
	</div>
	<script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>
	<script>
		function toggleYesNo(checkbox, targetId) {
			var target = document.getElementById(targetId);
			if (checkbox.checked) {
				target.textContent = checkbox.dataset.yes;
			} else {
				target.textContent = checkbox.dataset.no;
			}
		}
		function saveConfig() {
			var formData = new FormData();
			var inputs = document.querySelectorAll('input, select, textarea');
			inputs.forEach(function(input) {
				if (input.type === 'checkbox') {
					formData.append(input.name, input.checked ? 'on' : 'off');
				} else {
					formData.append(input.name, input.value);
				}
			});
			fetch('/save', { method: 'POST', body: formData })
				.then(response => response.text())
				.then(data => { window.location.href = '/success'; })
				.catch(error => { alert('Error saving config: ' + error); });
		}
	</script>
</body>
</html>`,
		lang,
		t.ConfigurationPage,
		t.ConfigurationPage,
		t.LLMConfig,
		t.StorageConfiguration,
		t.LoggingConfiguration,
		t.ChannelsConfiguration,
		t.SkillsConfiguration,
		t.PluginsConfiguration,
		t.AgentsConfiguration,
		t.SchedulerConfiguration,
		llmTab,
		storageTab,
		loggingTab,
		channelsTab,
		skillsTab,
		pluginsTab,
		agentsTab,
		schedulerTab,
		t.SaveConfiguration,
	)
}

func generateLLMTab(t i18n.Translations) string {
	return fmt.Sprintf(`<div class="tab-pane fade show active" id="llm">
		<div class="config-card">
			<h2>%s</h2>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<select class="form-select" id="llmProvider" name="llmProvider">
					<option value="openai" selected>OpenAI</option>
					<option value="azure-openai">Azure OpenAI</option>
					<option value="anthropic">Anthropic Claude</option>
					<option value="google">Google Gemini</option>
					<option value="ollama">Ollama</option>
					<option value="local">Local LLM</option>
				</select>
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="password" class="form-control" id="llmApiKey" name="llmApiKey" placeholder="your-api-key">
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="llmModel" name="llmModel" value="gpt-4o">
			</div>
		</div>
	</div>`,
		t.LLMConfig,
		t.LLMProvider,
		t.HelpLLMProvider,
		t.LLMApiKey,
		t.HelpLLMApiKey,
		t.LLMModel,
		t.HelpLLMModel,
	)
}

func generateStorageTab(t i18n.Translations) string {
	return fmt.Sprintf(`<div class="tab-pane fade" id="storage">
		<div class="config-card">
			<h2>%s</h2>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="storagePath" name="storagePath" value="./data">
			</div>
		</div>
	</div>`,
		t.StorageConfiguration,
		t.StoragePath,
		t.HelpStoragePath,
	)
}

func generateLoggingTab(t i18n.Translations) string {
	return fmt.Sprintf(`<div class="tab-pane fade" id="logging">
		<div class="config-card">
			<h2>%s</h2>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<select class="form-select" id="logLevel" name="logLevel">
					<option value="debug">Debug</option>
					<option value="info" selected>Info</option>
					<option value="warn">Warn</option>
					<option value="error">Error</option>
				</select>
			</div>
		</div>
	</div>`,
		t.LoggingConfiguration,
		t.LogLevel,
		t.HelpLogLevel,
	)
}

func generateChannelsTab(t i18n.Translations) string {
	return fmt.Sprintf(`<div class="tab-pane fade" id="channels">
		<div class="config-card">
			<h2>%s</h2>
			<div class="form-group">
				<span class="label-title">%s</span>
				<label class="toggle-switch">
					<input type="checkbox" name="channelsEnabled" checked onchange="toggleYesNo(this, 'channelsEnabledText')" data-yes="%s" data-no="%s">
					<span class="slider"></span>
				</label>
				<span id="channelsEnabledText">%s</span>
			</div>
		</div>
	</div>`,
		t.ChannelsConfiguration,
		t.ChannelsEnabled,
		t.Yes,
		t.No,
		t.Yes,
	)
}

func generateSkillsTab(t i18n.Translations) string {
	return fmt.Sprintf(`<div class="tab-pane fade" id="skills">
		<div class="config-card">
			<h2>%s</h2>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<label class="toggle-switch">
					<input type="checkbox" name="skillsEnabled" checked onchange="toggleYesNo(this, 'skillsEnabledText')" data-yes="%s" data-no="%s">
					<span class="slider"></span>
				</label>
				<span id="skillsEnabledText">%s</span>
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="skillsPath" name="skillsPath" value="./skills">
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="skillsAllowlist" name="skillsAllowlist" placeholder="skill1,skill2,skill3">
			</div>
			<h3>%s</h3>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="clawhubApiKey" name="clawhubApiKey" placeholder="%s">
			</div>
		</div>
	</div>`,
		t.SkillsConfiguration,
		t.SkillsEnabled,
		t.HelpSkillsEnabled,
		t.Yes,
		t.No,
		t.Yes,
		t.SkillsPath,
		t.HelpSkillsPath,
		t.SkillsAllowlist,
		t.HelpSkillsAllowlist,
		t.ClawhubSettings,
		t.ClawhubApiKey,
		t.HelpClawhubApiKey,
		t.ExampleApiKey,
	)
}

func generatePluginsTab(t i18n.Translations) string {
	return fmt.Sprintf(`<div class="tab-pane fade" id="plugins">
		<div class="config-card">
			<h2>%s</h2>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<label class="toggle-switch">
					<input type="checkbox" name="pluginsEnabled" checked onchange="toggleYesNo(this, 'pluginsEnabledText')" data-yes="%s" data-no="%s">
					<span class="slider"></span>
				</label>
				<span id="pluginsEnabledText">%s</span>
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="pluginsPath" name="pluginsPath" value="./plugins">
			</div>
		</div>
	</div>`,
		t.PluginsConfiguration,
		t.PluginsEnabled,
		t.HelpPluginsEnabled,
		t.Yes,
		t.No,
		t.Yes,
		t.PluginsPath,
		t.HelpPluginsPath,
	)
}

func generateAgentsTab(t i18n.Translations, agents []AgentSettings) string {
	agentsHTML := ""
	for i, agent := range agents {
		agentsHTML += generateAgentSettingsComponent(t, agent, i)
	}
	
	return fmt.Sprintf(`<div class="tab-pane fade" id="agents">
		<div class="config-card">
			<h2>%s</h2>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<label class="toggle-switch">
					<input type="checkbox" name="agentsEnabled" checked onchange="toggleYesNo(this, 'agentsEnabledText')" data-yes="%s" data-no="%s">
					<span class="slider"></span>
				</label>
				<span id="agentsEnabledText">%s</span>
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="agentsDefaultsModel" name="agentsDefaultsModel" value="gpt-4o">
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="agentsDefaultsWorkspace" name="agentsDefaultsWorkspace" value="./workspace">
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="number" class="form-control" id="agentsDefaultsTimeout" name="agentsDefaultsTimeout" value="300" min="1" max="3600">
			</div>
			<h3>%s</h3>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="agentsDefaultsSoulName" name="agentsDefaultsSoulName" placeholder="%s">
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="agentsDefaultsSoulEmoji" name="agentsDefaultsSoulEmoji" placeholder="%s">
			</div>
			<h3>%s</h3>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="agentsDefaultsSkills" name="agentsDefaultsSkills" placeholder="%s">
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="agentsDefaultsSecretSkills" name="agentsDefaultsSecretSkills" placeholder="%s">
			</div>
			<h3>%s</h3>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="agentsDefaultsAllowDirs" name="agentsDefaultsAllowDirs" placeholder="%s">
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="agentsDefaultsDenyDirs" name="agentsDefaultsDenyDirs" placeholder="%s">
			</div>
			<h3>%s</h3>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<select class="form-select" id="sandboxMode" name="sandboxMode">
					<option value="off" selected>Off</option>
					<option value="non-main">Non-Main</option>
					<option value="all">All</option>
				</select>
			</div>
		</div>
		<h3>%s</h3>
		<input type="hidden" name="agentCount" value="%d">
		%s
	</div>`,
		t.AgentsConfiguration,
		t.AgentsEnabled,
		t.HelpAgentsEnabled,
		t.Yes,
		t.No,
		t.Yes,
		t.AgentsDefaultsModel,
		t.HelpAgentsDefaultsModel,
		t.AgentsDefaultsWorkspace,
		t.HelpAgentsDefaultsWorkspace,
		t.AgentsDefaultsTimeout,
		t.HelpAgentsDefaultsTimeout,
		t.SoulSettings,
		t.AgentsDefaultsSoulName,
		t.HelpAgentsDefaultsSoulName,
		t.ExampleSoulName,
		t.AgentsDefaultsSoulEmoji,
		t.HelpAgentsDefaultsSoulEmoji,
		t.ExampleSoulEmoji,
		t.SkillsSettings,
		t.AgentsDefaultsSkills,
		t.HelpAgentsDefaultsSkills,
		t.ExampleSkills,
		t.AgentsDefaultsSecretSkills,
		t.HelpAgentsDefaultsSecretSkills,
		t.ExampleSecretSkills,
		t.DirectorySettings,
		t.AgentsDefaultsAllowDirs,
		t.HelpAgentsDefaultsAllowDirs,
		t.ExampleAllowDirs,
		t.AgentsDefaultsDenyDirs,
		t.HelpAgentsDefaultsDenyDirs,
		t.ExampleDenyDirs,
		t.SandboxSettings,
		t.SandboxMode,
		t.HelpSandboxMode,
		t.AgentsConfiguration,
		len(agents),
		agentsHTML,
	)
}

func generateSchedulerTab(t i18n.Translations) string {
	return fmt.Sprintf(`<div class="tab-pane fade" id="scheduler">
		<div class="config-card">
			<h2>%s</h2>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<label class="toggle-switch">
					<input type="checkbox" name="schedulerEnabled" onchange="toggleYesNo(this, 'schedulerEnabledText')" data-yes="%s" data-no="%s">
					<span class="slider"></span>
				</label>
				<span id="schedulerEnabledText">%s</span>
			</div>
			<div class="form-group">
				<span class="label-title">%s</span>
				<span class="label-help">%s</span>
				<input type="text" class="form-control" id="schedulerMqttUrl" name="schedulerMqttUrl" value="tcp://localhost:1883">
			</div>
		</div>
	</div>`,
		t.SchedulerConfiguration,
		t.SchedulerEnabled,
		t.HelpSchedulerEnabled,
		t.Yes,
		t.No,
		t.No,
		t.SchedulerMqttUrl,
		t.HelpSchedulerMqttUrl,
	)
}

func generateSuccessPage(lang string, t i18n.Translations) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>%s</title>
	<link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
	<style>
		body { background-color: #0d1117; color: #c9d1d9; display: flex; justify-content: center; align-items: center; min-height: 100vh; }
		.success-container { text-align: center; padding: 40px; background-color: #161b22; border-radius: 12px; border: 1px solid #30363d; }
		.success-icon { font-size: 4rem; margin-bottom: 20px; color: #58a6ff; }
		.success-message { font-size: 1.5rem; color: #58a6ff; margin-bottom: 10px; }
		.info-message { color: #8b949e; margin-bottom: 10px; }
		.btn-primary { background-color: #58a6ff; border-color: #58a6ff; padding: 10px 24px; border-radius: 6px; font-weight: 500; color: white; text-decoration: none; }
		.btn-primary:hover { background-color: #4895e0; }
	</style>
</head>
<body>
	<div class="success-container">
		<div class="success-icon">✓</div>
		<div class="success-message">%s</div>
		<div class="info-message">%s</div>
		<a href="/" class="btn btn-primary mt-4">%s</a>
	</div>
</body>
</html>`,
		lang,
		t.ConfigurationSaved,
		t.ConfigurationSavedSuccessfully,
		t.ReturnToConfigPage,
		t.BackToConfig,
	)
}


