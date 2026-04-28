document.addEventListener("DOMContentLoaded", function () {
  var openButton = document.getElementById("openCommentBox");
  var closeButton = document.getElementById("closeCommentBox");
  var composer = document.getElementById("commentComposer");
  var backdrop = document.getElementById("commentBackdrop");
  var submitButton = composer ? composer.querySelector(".submit-comment-button") : null;

  if (!openButton || !closeButton || !composer || !backdrop) {
    return;
  }

  function openComposer() {
    composer.classList.add("is-open");
    backdrop.classList.add("is-open");
  }

  function closeComposer() {
    composer.classList.remove("is-open");
    backdrop.classList.remove("is-open");
  }

  openButton.addEventListener("click", openComposer);
  closeButton.addEventListener("click", closeComposer);
  backdrop.addEventListener("click", closeComposer);

  // Handle form submission
  if (composer && submitButton) {
    composer.addEventListener("submit", function (e) {
      e.preventDefault();
      var formData = new FormData(composer);
      
      fetch("/comments/create", {
        method: "POST",
        body: formData
      })
      .then(function (response) {
        if (response.ok) {
          // Reload page to show new comment
          window.location.reload();
        } else {
          alert("Failed to post comment");
        }
      })
      .catch(function (error) {
        console.error("Error:", error);
        alert("Error posting comment");
      });
    });
  }
});

document.addEventListener("DOMContentLoaded", function () {
  var emptyState = document.getElementById("emptyBioState");
  var filledState = document.getElementById("filledBioState");
  var openFromEmpty = document.getElementById("openBioEditorFromEmpty");
  var editButton = document.getElementById("editBioButton");
  var removeButton = document.getElementById("removeBioButton");
  var closeEditor = document.getElementById("closeBioEditor");
  var cancelButton = document.getElementById("cancelBioEdit");
  var saveButton = document.getElementById("saveBioEdit");
  var editorSheet = document.getElementById("bioEditorSheet");
  var editorBackdrop = document.getElementById("bioEditorBackdrop");
  var editorInput = document.getElementById("bioEditorInput");
  var bioText = document.getElementById("profileBioText");
  var characterCount = document.getElementById("bioCharacterCount");

  if (
    !emptyState ||
    !filledState ||
    !openFromEmpty ||
    !editorSheet ||
    !editorBackdrop ||
    !editorInput ||
    !bioText ||
    !characterCount
  ) {
    return;
  }

  function updateCount() {
    characterCount.textContent = editorInput.value.length + "/150";
  }

  function showEmptyState() {
    emptyState.classList.remove("is-hidden");
    filledState.classList.add("is-hidden");
  }

  function showFilledState() {
    emptyState.classList.add("is-hidden");
    filledState.classList.remove("is-hidden");
  }

  function openEditor() {
    editorSheet.classList.add("is-open");
    editorBackdrop.classList.add("is-open");
    updateCount();
  }

  function closeEditorPanel() {
    editorSheet.classList.remove("is-open");
    editorBackdrop.classList.remove("is-open");
  }

  openFromEmpty.addEventListener("click", openEditor);

  if (editButton) {
    editButton.addEventListener("click", function () {
      editorInput.value = bioText.textContent.trim();
      updateCount();
      openEditor();
    });
  }

  if (removeButton) {
    removeButton.addEventListener("click", function () {
      editorInput.value = "";
      updateCount();
      showEmptyState();
    });
  }

  if (closeEditor) {
    closeEditor.addEventListener("click", closeEditorPanel);
  }

  if (cancelButton) {
    cancelButton.addEventListener("click", closeEditorPanel);
  }

  if (saveButton) {
    saveButton.addEventListener("click", function () {
      var nextBio = editorInput.value.trim();

      if (!nextBio) {
        showEmptyState();
      } else {
        bioText.textContent = nextBio;
        showFilledState();
      }

      closeEditorPanel();
    });
  }

  editorBackdrop.addEventListener("click", closeEditorPanel);
  editorInput.addEventListener("input", updateCount);
  updateCount();
});
