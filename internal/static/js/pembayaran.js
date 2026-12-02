const pembayaran = document.getElementById("pembayaran");
const simpanButton = document.getElementById("simpan_button");

document
  .getElementById("close_pembayaran")
  .addEventListener("click", closePembayaran);

const csrfToken = document.querySelector('meta[name="csrf-token"]').content;
const noMeja = document.querySelector('meta[name="nomor-meja"]').content;

function closePembayaran() {
  console.log("close pembayaran");
  window.location.href = `/meja/${noMeja}/cart`;
}

pembayaran.addEventListener("submit", async (e) => {
  e.preventDefault();
  simpanButton.disabled = true;
  const namaPemesan = document.getElementById("nama_pemesan").value;
  const emailPemesan = document.getElementById("email_pemesan").value;
  const metodePembayaran = document.querySelector(
    'input[name="metode_pembayaran"]:checked',
  )?.value;

  try {
    const response = await fetch(`/meja/${noMeja}/pembayaran`, {
      method: "POST",
      body: JSON.stringify({
        nama_pemesan: namaPemesan,
        email_pemesan: emailPemesan,
        metode_pembayaran: metodePembayaran,
      }),
      headers: {
        "X-CSRF-Token": csrfToken,
        // "Redirect-Route": `/meja/${noMeja}/cart`,
      },
    });
    if (!response.ok) {
      console.log(response);
      throw new Error("Gagal menambahkan pembayaran");
    }
    window.location.href = response.url;
  } catch (error) {
    console.error(error);
    alert("Gagal menambahkan pembayaran. Silakan coba kembali.");
  } finally {
    simpanButton.disabled = false;
  }
});
