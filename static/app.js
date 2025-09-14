function upload() {
  let files = document.getElementById('files').files;
  for (let f of files) {
    let formData = new FormData();
    formData.append("files", f);

    let div = document.createElement("div");
    div.innerHTML = f.name + '<div class="progress"><div class="bar"></div></div>';
    document.getElementById("progress").appendChild(div);
    let bar = div.querySelector(".bar");

    let xhr = new XMLHttpRequest();
    xhr.open("POST", "/");
    xhr.upload.onprogress = function(e) {
      if (e.lengthComputable) {
        let percent = (e.loaded / e.total) * 100;
        bar.style.width = percent + "%";
      }
    };
    xhr.onload = function() {
      bar.style.background = xhr.status == 200 ? "blue" : "red";
      if (xhr.status == 200) location.reload();
    };
    xhr.send(formData);
  }
}