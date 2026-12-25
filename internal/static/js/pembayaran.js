const pembayaran = document.getElementById("pembayaran");
const simpanButton = document.getElementById("simpan_button");

document
  .getElementById("close_pembayaran")
  .addEventListener("click", closePembayaran);

const csrfToken = document.querySelector('meta[name="csrf-token"]').content;
const noMeja = document.querySelector('meta[name="nomor-meja"]').content;
const idPesanan = document.querySelector('meta[name="id-pesanan"]').content;

function closePembayaran() {
  window.location.href = `/meja/${noMeja}`;
}

const errToast = new Toast();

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
        "X-Requested-With": "XMLHttpRequest",
      },
    });
    const result = await response.json();

    if (!response.ok) {
      console.log(result);
      throw new Error(result.error || "Gagal menambahkan pembayaran");
    }

    console.log("Token:", result.snap.token);
    console.log("Redirect URL:", result.snap.redirect_url);
    console.log("Pesanan ID:", result.snap.pesanan_id);
    const pesananID = result.snap.pesanan_id;

    window.snap.pay(result.snap.token, {
      onSuccess: function (result) {
        /* You may add your own implementation here */
        console.log("Pembayaran berhasil:", result);

        window.location.href = `/meja/${noMeja}/pesanan/${pesananID}`;
      },
      onPending: function (result) {
        /* You may add your own implementation here */
        alert("wating your payment!");
        console.log(result);
      },
      onError: function (result) {
        /* You may add your own implementation here */
        alert("payment failed!");
        console.log(result);
      },
      onClose: function () {
        /* You may add your own implementation here */
        alert("you closed the popup without finishing the payment");
      },
    });
  } catch (error) {
    console.error(error);
    errToast.show({
      type: "error",
      title: "Gagal membuat pembayaran.",
      message: error.message,
    });
  } finally {
    simpanButton.disabled = false;
  }
});

const expiresDiv = document.getElementById("expires_countdown");
const expiresTime = new Date(expiresDiv.dataset.expires).getTime();

let countdownInterval = null;
let isCancelling = false;

const updateCountdown = () => {
  const remaining = expiresTime - Date.now();

  if (remaining <= 0) {
    expiresDiv.innerHTML = "00:00";

    if (countdownInterval) {
      clearInterval(countdownInterval);
    }

    if (!isCancelling) {
      isCancelling = true;
      batalkanPesanan(idPesanan);
    }

    return;
  }

  const minutes = Math.floor(remaining / 60000);
  const seconds = Math.floor((remaining % 60000) / 1000);

  expiresDiv.innerHTML = `${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`;
};

updateCountdown();

if (!isCancelling && Date.now() < expiresTime) {
  countdownInterval = setInterval(updateCountdown, 1000);
}

async function batalkanPesanan(id) {
  const url = `/meja/${noMeja}/pesanan/${id}`;

  try {
    const response = await fetch(url, {
      method: "PATCH",
      headers: {
        "X-CSRF-Token": csrfToken,
        "X-Requested-With": "XMLHttpRequest",
      },
    });

    if (!response.ok) {
      throw new Error("Gagal membatalkan pesanan");
    }

    window.location.href = `/meja/${noMeja}`;
  } catch (error) {
    console.error(error);
    isCancelling = false;
  }
}
