window.signOut = async (event) => {
  event.preventDefault();
  const ok = await window.apiPost('{{ $.Static.Paths.BackendUsersSignOut }}', null);
  if (ok) window.location.href = '{{ $.Static.Paths.FrontendInstalledApps }}';
}

window.reloadFrontend = async () => {
  const ok = await window.apiPost('{{ $.Static.Paths.BackendReloadFrontendTemplatesFromFileSystem }}', null);
  if (ok) window.reloadPageAndShowSnackbar("Frontend templates reloaded successfully.");
}

window.toggleFiringAlert = async (path) => {
  const ok = await window.apiPost(path, null)
  if (ok) window.reloadPageAndShowSnackbar("Development alert state toggled.")
}

window.flushLogs = async () => {
  const ok = await window.apiPost('{{ $.Static.Paths.BackendLogsFlush }}', null)
  if (ok) window.showSnackbar("Logs flushed successfully.")
}

window.collectMetrics = async () => {
  const ok = await window.apiPost('{{ $.Static.Paths.BackendMetricsCollect }}', null)
  if (ok) window.showSnackbar("Metrics collected successfully.")
}

window.resetTestState = async () => {
  const confirmed = await window.confirmDialog("Reset test state to snapshot? This removes current test data.")
  if (!confirmed) return

  const ok = await window.apiPost('{{ $.Static.Paths.BackendResetTestState }}', null)
  if (ok) window.reloadPageAndShowSnackbar("Test state reset successfully.")
}

window.updateOperationIndicator = async function() {
  const requestIndicatorElement = document.getElementById('request-indicator')
  const currentOperationElement = document.getElementById('current-operation')
  if (!requestIndicatorElement || !currentOperationElement) return

  try {
    const response = await window.doRequest('{{$.Static.Paths.BackendAppOperationInfo}}')
    if (!response.ok) return
    const data = await response.json()

    if (data.is_ongoing) {
      requestIndicatorElement.style.display = 'inline-block'
      currentOperationElement.textContent = (data.operations || []).join(', ')
    } else {
      requestIndicatorElement.style.display = 'none'
      currentOperationElement.textContent = ''
    }

  } catch (error) {
    console.log(error)
    requestIndicatorElement.style.display = 'none'
    currentOperationElement.textContent = ''
  }
}

window.startOperationIndicatorPolling = function() {
  const pollOnce = async () => {
    await window.updateOperationIndicator()
    window.setTimeout(pollOnce, 1000)
  }
  pollOnce()
}

window.wipeLogs = async () => {
  const ok = await window.apiPost('{{ $.Static.Paths.BackendLogsWipe }}', null)
  if (ok) window.showSnackbar("Logs emptied successfully.")
}

window.wipeMetrics = async () => {
  const ok = await window.apiPost('{{ $.Static.Paths.BackendMetricsWipe }}', null)
  if (ok) window.showSnackbar("Metrics emptied successfully.")
}
