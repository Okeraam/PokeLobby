// Cambiar foto de perfil: al hacer click en la foto se abre el selector de
// archivos, y al elegir una imagen el formulario se envia solo.
document.addEventListener("DOMContentLoaded", function () {
    var photo = document.getElementById("profile-photo");
    var form = document.getElementById("profile-photo-form");
    var input = document.getElementById("profile-photo-input");
    if (!photo || !form || !input) {
        return;
    }

    photo.addEventListener("click", function () {
        input.click();
    });

    photo.addEventListener("keydown", function (event) {
        if (event.key === "Enter" || event.key === " ") {
            event.preventDefault();
            input.click();
        }
    });

    input.addEventListener("change", function () {
        if (input.files.length > 0) {
            form.submit();
        }
    });
});
