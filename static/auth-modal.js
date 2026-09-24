// Modal de Login/Register. Esto es UNICAMENTE la vista: abre/cierra el
// modal y cambia entre el formulario de Login y el de Register. El submit
// de los formularios esta interceptado con preventDefault() para que no
// navegue a ningun lado; la logica real de autenticacion (validar,
// mandar la peticion, manejar errores, etc.) la conecta quien haga el
// backend.
document.addEventListener("DOMContentLoaded", function () {
    var overlay = document.getElementById("auth-modal-overlay");
    if (!overlay) {
        return;
    }

    var title = document.getElementById("auth-modal-title");
    var loginForm = document.getElementById("login-form");
    var registerForm = document.getElementById("register-form");

    var btnOpenLogin = document.getElementById("btn-open-login");
    var btnOpenRegister = document.getElementById("btn-open-register");
    var btnClose = document.getElementById("auth-modal-close");
    var switchToRegister = document.getElementById("switch-to-register");
    var switchToLogin = document.getElementById("switch-to-login");

    function showLogin() {
        title.textContent = "Login";
        loginForm.classList.remove("hidden");
        registerForm.classList.add("hidden");
    }

    function showRegister() {
        title.textContent = "Register";
        registerForm.classList.remove("hidden");
        loginForm.classList.add("hidden");
    }

    function openModal(which) {
        overlay.classList.remove("hidden");
        if (which === "register") {
            showRegister();
        } else {
            showLogin();
        }
    }

    function closeModal() {
        overlay.classList.add("hidden");
    }

    if (btnOpenLogin) {
        btnOpenLogin.addEventListener("click", function () {
            openModal("login");
        });
    }

    if (btnOpenRegister) {
        btnOpenRegister.addEventListener("click", function () {
            openModal("register");
        });
    }

    if (btnClose) {
        btnClose.addEventListener("click", closeModal);
    }

    // Cerrar al hacer click fuera del cuadro del modal (en el overlay).
    overlay.addEventListener("click", function (event) {
        if (event.target === overlay) {
            closeModal();
        }
    });

    // Cerrar con Escape.
    document.addEventListener("keydown", function (event) {
        if (event.key === "Escape" && !overlay.classList.contains("hidden")) {
            closeModal();
        }
    });

    if (switchToRegister) {
        switchToRegister.addEventListener("click", function (event) {
            event.preventDefault();
            showRegister();
        });
    }

    if (switchToLogin) {
        switchToLogin.addEventListener("click", function (event) {
            event.preventDefault();
            showLogin();
        });
    }

    // Solo vista: no se manda nada a ningun lado todavia.
    /*[loginForm, registerForm].forEach(function (form) {
        form.addEventListener("submit", function (event) {
            event.preventDefault();
        });
    });*/
});