window.applyExtensions = async (appId) => {
    const checked = document.querySelectorAll('#app-extensions input:checked')
    const ok = await doNetworkChangedRequest('{{ $.Static.Paths.BackendAppsSetEnabledProfiles }}', {
        app_id: appId,
        enabled_profiles: Array.from(checked, box => box.value),
    })
    if (ok) location.reload()
}
