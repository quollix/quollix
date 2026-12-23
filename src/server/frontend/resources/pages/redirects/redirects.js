async function deleteRedirect(sourceDomain) {
  if (!(await confirmDialog(`Delete the redirect for ${sourceDomain}?`))) return;
  const ok = await apiPost('{{ $.Static.Paths.BackendRedirectsDelete }}', { source_domain: sourceDomain });
  if (ok) {
    reloadPageAndShowSnackbar('Redirect deleted.');
  }
}

document.getElementById('redirect-create-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const sourceDomain = document.getElementById('redirect-source-domain').value.trim();
  const targetDomain = document.getElementById('redirect-target-domain').value.trim();
  const ok = await apiPost('{{ $.Static.Paths.BackendRedirectsAdd }}', { source_domain: sourceDomain, target_domain: targetDomain });
  if (ok) {
    reloadPageAndShowSnackbar('Redirect added.');
  }
});

document.getElementById('redirects-table').addEventListener('click', (event) => {
  const button = event.target.closest('.redirect-delete-button');
  if (button) deleteRedirect(button.dataset.sourceDomain);
});
