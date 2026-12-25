package testcase

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpoptions"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testutilsinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

type TestCase struct {
	Name                  string `yaml:"name"`
	TestType              string `yaml:"test_type"`
	Command               string `yaml:"command,omitempty"`
	Script                string `yaml:"script,omitempty"`
	Url                   string `yaml:"url,omitempty"`
	Method                string `yaml:"method,omitempty"`
	AllowedExitCodes      []int  `yaml:"allowed_exit_codes,omitempty"`
	Description           string `yaml:"description"`
	Port                  string `yaml:"port,omitempty"`
	Host                  string `yaml:"host,omitempty"`
	Namespace             string `yaml:"namespace,omitempty"`
	Cluster               string `yaml:"cluster,omitempty"`
	ResourceName          string `yaml:"resource_name,omitempty"`
	SecretKey             string `yaml:"secret_key" json:"secret_key"`
	ConfigMapKey          string `yaml:"configmap_key" json:"configmap_key"`
	YamlPath              string `yaml:"yaml_path" json:"yaml_path"`
	ExpectedValue         any    `yaml:"expected_value" json:"expected_value"`
	TargetHost            string `yaml:"target_host" json:"target_host"`
	TargetUser            string `yaml:"target_user" json:"target_user"`
	TargetPort            int    `yaml:"target_port" json:"target_port"`
	Endpoint              string `yaml:"endpoint,omitempty"`
	Bucket                string `yaml:"bucket,omitempty"`
	ObjectKey             string `yaml:"object_key,omitempty"`
	RunbookLinks          any    `yaml:"runbook_links,omitempty"`
	HintsForInvestigation string `yaml:"hints_for_investigation,omitempty"`

	data            any
	commandExecutor commandexecutorinterfaces.CommandExecutor
}

func (t *TestCase) GetName() (string, error) {
	if t.Name == "" {
		return "", tracederrors.TracedError("name not set")
	}

	return t.Name, nil
}

func (t *TestCase) GetTestType() (string, error) {
	if t.TestType == "" {
		return "", tracederrors.TracedError("test type not set")
	}

	return t.TestType, nil
}

func (t *TestCase) GetCommand() (string, error) {
	if t.Command == "" {
		return "", tracederrors.TracedError("command not set")
	}

	return t.Command, nil
}

func (t *TestCase) GetScript() (string, error) {
	if t.Script == "" {
		return "", tracederrors.TracedError("script not set")
	}

	return t.Script, nil
}

// Returns the bash one-liner (command) or the bash script (script) to run.
//
// Exactly one of command and script has to be set. Whitespace only values count as not set.
func (t *TestCase) GetBashScript() (string, error) {
	hasCommand := strings.TrimSpace(t.Command) != ""
	hasScript := strings.TrimSpace(t.Script) != ""

	if hasCommand && hasScript {
		return "", tracederrors.TracedError("Only one of command and script can be set for a bash test.")
	}

	if hasScript {
		return t.Script, nil
	}

	if hasCommand {
		return t.Command, nil
	}

	return "", tracederrors.TracedError("Either command or script has to be set for a bash test.")
}

func (t *TestCase) GetUrl() (string, error) {
	if t.Url == "" {
		return "", tracederrors.TracedError("url not set")
	}

	return t.Url, nil
}

// Returns the upper case HTTP method.
// If no method is set the default "GET" is returned.
func (t *TestCase) GetMethod() (string, error) {
	method := strings.TrimSpace(t.Method)

	if strings.ContainsAny(method, " \t\r\n") {
		return "", tracederrors.TracedErrorf("Invalid method '%s'", t.Method)
	}

	return (&httpoptions.RequestOptions{Method: method}).GetMethodOrDefault()
}

// Returns the HTTP status codes accepted as success.
// If no allowed status codes are set the default [200] is returned.
func (t *TestCase) GetAllowedExitCodes() ([]int, error) {
	if len(t.AllowedExitCodes) == 0 {
		return []int{http.StatusOK}, nil
	}

	for _, code := range t.AllowedExitCodes {
		if code < 100 || code > 599 {
			return nil, tracederrors.TracedErrorf("Invalid allowed_exit_codes entry '%d'. A HTTP status code between 100 and 599 is expected.", code)
		}
	}

	return slices.Clone(t.AllowedExitCodes), nil
}

func (t *TestCase) GetHost() (string, error) {
	if t.Host == "" {
		return "", tracederrors.TracedError("host not set")
	}

	return t.Host, nil
}

func (t *TestCase) GetPort() (int, error) {
	if t.Port == "" {
		return 0, tracederrors.TracedError("port not set")
	}

	port, err := strconv.Atoi(t.Port)
	if err != nil {
		return 0, tracederrors.TracedErrorf("Failed to convert the given port '%s' to an int", t.Port)
	}

	return port, nil
}

func (t *TestCase) GetNamespace() (string, error) {
	if t.Namespace == "" {
		return "", tracederrors.TracedError("namespace not set")
	}

	return t.Namespace, nil
}

func (t *TestCase) GetCluster() (string, error) {
	if t.Cluster == "" {
		return "", tracederrors.TracedError("cluster not set")
	}

	return t.Cluster, nil
}

func (t *TestCase) GetResourceName() (string, error) {
	if t.ResourceName == "" {
		return "", tracederrors.TracedError("resource_name not set")
	}

	return t.ResourceName, nil
}

func (t *TestCase) SetCommandExecutor(commandExecutor commandexecutorinterfaces.CommandExecutor) error {
	if commandExecutor == nil {
		return tracederrors.TracedErrorNil("commandExecutor")
	}

	t.commandExecutor = commandExecutor

	return nil
}

func (t *TestCase) Run(ctx context.Context) (testutilsinterfaces.TestResult, error) {
	name, err := t.GetName()
	if err != nil {
		return nil, err
	}

	testType, err := t.GetTestType()
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Run test case '%s' of type '%s' started.", name, testType)

	executor, err := GetTestCaseExecutorByTestType(testType, t)
	if err != nil {
		return nil, err
	}

	if t.commandExecutor == nil {
		return nil, tracederrors.TracedError("commandExecutor not set on TestCase. TestSuite must call SetCommandExecutor before Run.")
	}

	result, err := executor.Run(ctx, t.commandExecutor)
	if err != nil {
		return nil, err
	}

	result.LogResult(ctx)

	logging.LogInfoByCtxf(ctx, "Run test case '%s' of type '%s' finished.", name, testType)

	return result, nil
}

func (t *TestCase) SetData(data any) error {
	if data == nil {
		return tracederrors.TracedErrorNil("data")
	}

	t.data = data

	return nil
}

func (t *TestCase) GetSecretKey() (string, error) {
	if t.SecretKey == "" {
		return "", tracederrors.TracedErrorEmptyString("SecretKey")
	}
	return t.SecretKey, nil
}

func (t *TestCase) GetConfigMapKey() (string, error) {
	if t.ConfigMapKey == "" {
		return "", tracederrors.TracedErrorEmptyString("configmap_key")
	}
	return t.ConfigMapKey, nil
}

func (t *TestCase) GetYamlPath() (string, error) {
	if t.YamlPath == "" {
		return "", tracederrors.TracedErrorEmptyString("yaml_path")
	}
	return t.YamlPath, nil
}

func (t *TestCase) GetExpectedValue() (any, error) {
	if t.ExpectedValue == nil {
		return nil, tracederrors.TracedError("expected_value not set")
	}
	return t.ExpectedValue, nil
}

func (t *TestCase) GetTargetHost() (string, error) {
	if t.TargetHost == "" {
		return "", tracederrors.TracedErrorEmptyString("TargetHost")
	}
	return t.TargetHost, nil
}

func (t *TestCase) GetTargetUser() (string, error) {
	if t.TargetUser == "" {
		return "", tracederrors.TracedErrorEmptyString("TargetUser")
	}
	return t.TargetUser, nil
}

func (t *TestCase) GetTargetPort() (int, error) {
	if t.TargetPort <= 0 {
		return 0, tracederrors.TracedError("TargetPort not set")
	}
	return t.TargetPort, nil
}

func (t *TestCase) GetRunbookLinks() ([]string, error) {
	if t.RunbookLinks == nil {
		return nil, tracederrors.TracedError("runbook_links not set")
	}

	// Handle single string case
	if linkStr, ok := t.RunbookLinks.(string); ok {
		if linkStr == "" {
			return nil, tracederrors.TracedErrorEmptyString("runbook_links")
		}
		return []string{linkStr}, nil
	}

	// Handle slice of strings case
	if linksSlice, ok := t.RunbookLinks.([]any); ok {
		links := make([]string, 0, len(linksSlice))
		for _, link := range linksSlice {
			if linkStr, ok := link.(string); ok {
				links = append(links, linkStr)
			} else {
				return nil, tracederrors.TracedErrorf("runbook_links contains non-string value")
			}
		}
		if len(links) == 0 {
			return nil, tracederrors.TracedErrorEmptyString("runbook_links")
		}
		return links, nil
	}

	return nil, tracederrors.TracedErrorf("runbook_links must be a string or array of strings")
}

func (t *TestCase) GetHintsForInvestigation() (string, error) {
	if t.HintsForInvestigation == "" {
		return "", tracederrors.TracedError("hints_for_investigation not set")
	}
	return t.HintsForInvestigation, nil
}

// FormatFailedMessage formats a failed message with runbook links and hints for investigation
func (t *TestCase) FormatFailedMessage(baseMessage string) string {
	message := baseMessage

	// Add runbook links
	links, err := t.GetRunbookLinks()
	if err != nil {
		message += "\nNo runbook_links set."
	} else {
		message += "\nRunbook links:"
		for _, link := range links {
			message += "\n  - " + link
		}
	}

	// Add hints for investigation
	hints, err := t.GetHintsForInvestigation()
	if err != nil {
		message += "\nNo hints_for_investigation set."
	} else {
		message += "\nHints for investigation: " + hints
	}

	return message
}
