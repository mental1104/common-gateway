const toolSelect = document.querySelector("#tool");
const tokenInput = document.querySelector("#token");
const textsInput = document.querySelector("#texts");
const fileInput = document.querySelector("#file");
const output = document.querySelector("#output");
const invokeButton = document.querySelector("#invoke");

/** 返回当前 Token 对应的 Authorization 请求头。 */
function authHeaders() {
  const token = tokenInput.value.trim();
  return token ? { Authorization: `Bearer ${token}` } : {};
}

/** 从后端加载启用工具，并按清单顺序填充下拉框。 */
async function loadTools() {
  const response = await fetch("/api/v1/tools", { headers: authHeaders() });
  const payload = await response.json();
  if (!response.ok) {
    throw new Error(payload.message || `加载工具失败: ${response.status}`);
  }
  toolSelect.replaceChildren();
  for (const tool of payload.tools) {
    const option = document.createElement("option");
    option.value = tool.id;
    option.textContent = `${tool.name} — ${tool.description}`;
    option.dataset.acceptFile = String(tool.accept_file);
    toolSelect.append(option);
  }
  refreshFileState();
}

/** 根据工具元数据决定是否允许选择文件。 */
function refreshFileState() {
  const option = toolSelect.selectedOptions[0];
  fileInput.disabled = !option || option.dataset.acceptFile !== "true";
  if (fileInput.disabled) {
    fileInput.value = "";
  }
}

/** 构造 multipart 请求并调用当前工具。 */
async function invokeTool() {
  const toolID = toolSelect.value;
  if (!toolID) {
    throw new Error("没有可调用工具");
  }

  const form = new FormData();
  for (const text of textsInput.value.split("\n")) {
    if (text.length > 0) {
      form.append("text", text);
    }
  }
  if (fileInput.files.length === 1) {
    form.append("file", fileInput.files[0]);
  }

  const response = await fetch(`/api/v1/tools/${encodeURIComponent(toolID)}/invoke`, {
    method: "POST",
    headers: authHeaders(),
    body: form,
  });
  const payload = await response.json();
  output.textContent = JSON.stringify(payload, null, 2);
  if (!response.ok) {
    throw new Error(payload.message || `调用失败: ${response.status}`);
  }
}

toolSelect.addEventListener("change", refreshFileState);
tokenInput.addEventListener("change", () => loadTools().catch(showError));
invokeButton.addEventListener("click", () => invokeTool().catch(showError));

/** 将启动或调用错误显示在结果区域。 */
function showError(error) {
  output.textContent = String(error);
}

loadTools().catch(showError);
