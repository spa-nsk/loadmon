    </div>
    {{if .InSession}}
    <div class="border-top mt-3 pt-2 small text-end text-muted">
      <a href="/help?tab=ui&route={{.CurrentRoute}}" class="link-secondary">Справка по этой странице</a>
      <span class="mx-1">·</span>
      <a href="/help/request?route={{.CurrentRoute}}" class="link-secondary">Предложить дополнение</a>
    </div>
    {{end}}
    </main>
  </body>
</html>
