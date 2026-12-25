    </div>
    </main>

    <div class="modal fade content-help-modal" id="contentHelpModal" tabindex="-1"
      aria-labelledby="contentHelpModalTitle" aria-hidden="true">
      <div class="modal-dialog modal-lg modal-dialog-centered modal-dialog-scrollable">
        <div class="modal-content">
          <div class="modal-header">
            <h2 class="modal-title fs-5" id="contentHelpModalTitle">Справка по этой странице</h2>
            <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Закрыть"></button>
          </div>
          <div class="modal-body">
            <div id="contentHelpLoading" class="text-muted small">Загрузка справки…</div>
            <div id="contentHelpContent" hidden>
              <div class="text-muted small mb-1" id="contentHelpUpdated"></div>
              <h3 class="h4" id="contentHelpDocTitle"></h3>
              <p class="text-muted" id="contentHelpDocSummary"></p>
              <div class="help-doc-content" id="contentHelpBody"></div>
            </div>
            <div id="contentHelpMessage" class="alert alert-secondary mb-0" hidden></div>
          </div>
          <div class="modal-footer flex-wrap justify-content-between gap-2">
            <div class="d-flex flex-wrap gap-2">
              <a class="btn btn-sm btn-outline-primary rounded-pill px-3" id="contentHelpCenterLink"
                href="/help?tab=ui" target="_blank" rel="noopener">Открыть центр справки</a>
              <a class="btn btn-sm btn-outline-secondary rounded-pill px-3" id="contentHelpRequestLink"
                href="/help/request" target="_blank" rel="noopener">Предложить дополнение</a>
            </div>
            <button type="button" class="btn btn-sm btn-primary rounded-pill px-3" data-bs-dismiss="modal">Вернуться к форме</button>
          </div>
        </div>
      </div>
    </div>

    <script>
      (function () {
        var modalEl = document.getElementById('contentHelpModal');
        if (!modalEl || typeof bootstrap === 'undefined') return;
        var modal = bootstrap.Modal.getOrCreateInstance(modalEl);
        var loadingEl = document.getElementById('contentHelpLoading');
        var contentEl = document.getElementById('contentHelpContent');
        var messageEl = document.getElementById('contentHelpMessage');
        var titleEl = document.getElementById('contentHelpDocTitle');
        var summaryEl = document.getElementById('contentHelpDocSummary');
        var updatedEl = document.getElementById('contentHelpUpdated');
        var bodyEl = document.getElementById('contentHelpBody');
        var centerLink = document.getElementById('contentHelpCenterLink');
        var requestLink = document.getElementById('contentHelpRequestLink');
        var cache = {};
        var requestSeq = 0;

        function setLinks(route, title) {
          var r = route || '';
          centerLink.href = '/help?tab=ui&route=' + encodeURIComponent(r);
          requestLink.href = '/help/request?route=' + encodeURIComponent(r) +
            (title ? '&page_title=' + encodeURIComponent(title) : '');
        }
        function showLoading() {
          loadingEl.hidden = false;
          contentEl.hidden = true;
          messageEl.hidden = true;
        }
        function showFound(data) {
          titleEl.textContent = data.title || '';
          summaryEl.textContent = data.summary || '';
          updatedEl.textContent = data.updated ? 'Обновлено ' + data.updated : '';
          bodyEl.innerHTML = data.html || '';
          loadingEl.hidden = true;
          messageEl.hidden = true;
          contentEl.hidden = false;
        }
        function showMessage(text) {
          messageEl.textContent = text;
          loadingEl.hidden = true;
          contentEl.hidden = true;
          messageEl.hidden = false;
        }
        function render(data, seq, route) {
          if (seq !== requestSeq) return;
          if (data && data.found) {
            showFound(data);
            setLinks(route, data.title || '');
            return;
          }
          showMessage('Для этой страницы пока нет отдельной встроенной справки. Можно предложить дополнение — мы добавим описание.');
          setLinks(route, '');
        }
        function openHelp(route) {
          var r = route || '';
          requestSeq++;
          var seq = requestSeq;
          showLoading();
          setLinks(r, '');
          modal.show();
          if (Object.prototype.hasOwnProperty.call(cache, r)) {
            render(cache[r], seq, r);
            return;
          }
          fetch('/help/panel?route=' + encodeURIComponent(r), {
            credentials: 'same-origin',
            headers: { 'Accept': 'application/json' }
          }).then(function (resp) {
            if (!resp.ok) throw new Error('HTTP ' + resp.status);
            var ct = (resp.headers.get('content-type') || '').toLowerCase();
            if (ct.indexOf('application/json') < 0) throw new Error('bad content type');
            return resp.json();
          }).then(function (data) {
            cache[r] = data;
            render(data, seq, r);
          }).catch(function () {
            if (seq !== requestSeq) return;
            showMessage('Не удалось загрузить справку. Откройте центр справки в новой вкладке или попробуйте ещё раз.');
          });
        }
        document.addEventListener('click', function (ev) {
          var target = ev.target;
          var trigger = target && target.closest ? target.closest('[data-content-help-route]') : null;
          if (!trigger) return;
          ev.preventDefault();
          openHelp(trigger.getAttribute('data-content-help-route') || '');
        });
      })();
    </script>
  </body>
</html>
