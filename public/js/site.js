// panniercms.com's one script. The site works without it; with it, copy
// buttons appear, and the search box shows results as you type. Its words
// come from the page (data-* attributes of <body>, which are site strings).
(function () {
    'use strict';
    var body = document.body;
    var live = document.querySelector('[data-live]');
    var say = function (text) {
        if (!live) return;
        live.textContent = '';
        setTimeout(function () { live.textContent = text; }, 30);
    };

    // Copy buttons, beside commands and code.
    document.querySelectorAll('.copy').forEach(function (b) {
        b.hidden = false;
        b.addEventListener('click', function () {
            var box = b.closest('.code, .cmd');
            var code = box && box.querySelector('code');
            if (!code || !navigator.clipboard) return;
            navigator.clipboard.writeText(code.innerText.replace(/\n$/, '')).then(function () {
                var label = b.querySelector('span');
                var was = label.textContent;
                label.textContent = body.dataset.copied || 'Copied';
                say(body.dataset.copiedNotice || 'Copied.');
                setTimeout(function () { label.textContent = was; }, 1600);
            }, function () {});
        });
    });

    // Code and tables that do not scroll sideways need no tab stop of their
    // own; measured again when the window or the fonts change.
    var fit = function () {
        document.querySelectorAll('.code pre, .cmd code, .table-wrap').forEach(function (el) {
            if (el.scrollWidth > el.clientWidth + 1) el.setAttribute('tabindex', '0');
            else el.removeAttribute('tabindex');
        });
    };
    fit();
    addEventListener('resize', fit);
    if (document.fonts) document.fonts.ready.then(fit);

    // Search as you type.
    var esc = function (s) {
        return String(s).replace(/[&<>"']/g, function (c) {
            return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
        });
    };
    var timer, seq = 0;
    var ask = function (q, done) {
        var mine = ++seq;
        fetch('/guides/search.json?q=' + encodeURIComponent(q), { headers: { Accept: 'application/json' } })
            .then(function (r) { return r.ok ? r.json() : null; })
            .then(function (data) { if (data && mine === seq) done(data); })
            .catch(function () {});
    };
    var item = function (r) {
        return '<li><a href="' + esc(r.url) + '"><span class="where">' + esc(r.guide) +
            (r.section ? ' <span aria-hidden="true">›</span> ' + esc(r.section) : '') + '</span>' +
            (r.snippet ? '<span class="snippet">' + r.snippet + '</span>' : '') + '</a></li>';
    };

    // The search page: the results below the box follow it.
    var page = document.querySelector('[data-search-page]');
    if (page) {
        var input = page.querySelector('input[name="q"]');
        var results = page.querySelector('[data-results]');
        input.addEventListener('input', function () {
            clearTimeout(timer);
            var q = input.value.trim();
            timer = setTimeout(function () {
                var url = new URL(location.href);
                if (q) url.searchParams.set('q', q); else url.searchParams.delete('q');
                history.replaceState(null, '', url);
                if (!q) { results.innerHTML = ''; return; }
                ask(q, function (data) {
                    var html = '<p class="found" role="status">' + esc(data.found) + '</p>';
                    if (data.results.length) html += '<ol class="result-list">' + data.results.map(item).join('') + '</ol>';
                    results.innerHTML = html;
                });
            }, 150);
        });
    }

    // Every other search box: a list of results under it.
    document.querySelectorAll('[data-search]').forEach(function (form) {
        if (page && page.contains(form)) return;
        var input = form.querySelector('input[name="q"]');
        var panel = form.querySelector('.live-results');
        if (!input || !panel) return;
        panel.setAttribute('role', 'region');
        panel.setAttribute('aria-label', body.dataset.searching || 'Results');
        var close = function () { panel.hidden = true; };
        input.setAttribute('aria-controls', panel.id = 'live-' + input.id);
        input.addEventListener('input', function () {
            clearTimeout(timer);
            var q = input.value.trim();
            if (q.length < 2) { close(); return; }
            timer = setTimeout(function () {
                ask(q, function (data) {
                    if (input.value.trim() !== data.query) return;
                    var html = '<p role="status">' + esc(data.found) + '</p>';
                    if (data.results.length) {
                        html += '<ul>' + data.results.map(item).join('') + '</ul>' +
                            '<p><a class="all" href="/guides/search?q=' + encodeURIComponent(q) + '">' + esc(body.dataset.seeAll || 'See every result') + '</a></p>';
                    }
                    panel.innerHTML = html;
                    panel.hidden = false;
                });
            }, 120);
        });
        // Down from the box goes to the first result; up and down move
        // between them; Escape closes the list and returns to the box.
        form.addEventListener('keydown', function (e) {
            var links = Array.prototype.slice.call(panel.querySelectorAll('a'));
            var at = links.indexOf(document.activeElement);
            if (e.key === 'Escape' && !panel.hidden) { close(); input.focus(); e.preventDefault(); }
            else if (e.key === 'ArrowDown' && links.length && !panel.hidden) { (links[at + 1] || links[0]).focus(); e.preventDefault(); }
            else if (e.key === 'ArrowUp' && at >= 0) { (at === 0 ? input : links[at - 1]).focus(); e.preventDefault(); }
        });
        document.addEventListener('click', function (e) { if (!form.contains(e.target)) close(); });
        form.addEventListener('focusout', function (e) {
            if (e.relatedTarget && !form.contains(e.relatedTarget)) close();
        });
    });
})();
