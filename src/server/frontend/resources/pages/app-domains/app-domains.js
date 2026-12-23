async function deleteAppDomain(sourceDomain) {
  if (!(await confirmDialog(`Delete the app domain for ${sourceDomain}?`))) return;
  const ok = await apiPost('{{ $.Static.Paths.BackendAppDomainsDelete }}', { source_domain: sourceDomain });
  if (ok) {
    reloadPageAndShowSnackbar('App domain deleted.');
  }
}

document.getElementById('app-domain-create-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const sourceDomain = document.getElementById('app-domain-source-domain').value.trim();
  const containerName = document.getElementById('app-domain-container-name').value;
  const ok = await apiPost('{{ $.Static.Paths.BackendAppDomainsAdd }}', { source_domain: sourceDomain, container_name: containerName });
  if (ok) {
    reloadPageAndShowSnackbar('App domain added.');
  }
});

document.getElementById('app-domains-table').addEventListener('click', (event) => {
  const button = event.target.closest('.app-domain-delete-button');
  if (button) deleteAppDomain(button.dataset.sourceDomain);
});
