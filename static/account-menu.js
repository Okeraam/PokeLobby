// Menu desplegable de la cuenta. Solo vista: abre/cierra el menu al hacer
// click en el nombre de usuario, y lo cierra al hacer click fuera o con Escape.
document.addEventListener("DOMContentLoaded", function () {
    var btn = document.getElementById("btn-account");
    var menu = document.getElementById("account-menu");
    if (!btn || !menu) {
        return;
    }

    function setOpen(open) {
        menu.classList.toggle("hidden", !open);
        btn.setAttribute("aria-expanded", open ? "true" : "false");
    }

    btn.addEventListener("click", function (event) {
        event.stopPropagation();
        setOpen(menu.classList.contains("hidden"));
    });

    // Click fuera del menu lo cierra.
    document.addEventListener("click", function (event) {
        if (!menu.contains(event.target)) {
            setOpen(false);
        }
    });

    // Escape lo cierra.
    document.addEventListener("keydown", function (event) {
        if (event.key === "Escape") {
            setOpen(false);
        }
    });
});