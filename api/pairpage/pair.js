(function () {
    'use strict';
    var code = decodeURIComponent(location.hash.slice(1)).toUpperCase();
    var valid = /^[0-9A-Z]{4}-?[0-9A-Z]{4}$/.test(code);
    var server = location.origin + location.pathname.replace(/\/pair\/?$/, '');
    document.getElementById('server').textContent = server.replace(/^https?:\/\//, '');
    var open = document.getElementById('open');
    if (!valid) {
        open.hidden = true;
        open.style.display = 'none';
        document.getElementById('missing').hidden = false;
        return;
    }
    document.getElementById('code').textContent = code;
    document.getElementById('codeline').hidden = false;
    open.href = 'monita://pair?server=' + encodeURIComponent(server) + '&code=' + encodeURIComponent(code);
})();
