document.addEventListener("DOMContentLoaded", function () {
    var form = document.getElementById("market-filter-form");
    if (!form) {
        return;
    }

    var debounceTimer;

    form.querySelectorAll('input[type="text"], input[type="number"]').forEach(function (field) {
        field.addEventListener("input", function () {
            clearTimeout(debounceTimer);
            debounceTimer = setTimeout(function () {
                form.submit();
            }, 500);
        });
    });

    form.querySelectorAll("select").forEach(function (field) {
        field.addEventListener("change", function () {
            form.submit();
        });
    });
});