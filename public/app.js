const API = "";  
const $ = (id) => document.getElementById(id);

let blockBermasalah = new Set();

function esc(v) {
  return String(v ?? "").replace(/[&<>"']/g, (c) =>
    ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}

async function getJSON(url, opts) {
  const res = await fetch(API + url, opts);
  return res.json();
}

async function loadPeminjaman() {
  try {
    const r = await getJSON("/api/peminjaman");
    const rows = r.data || [];
    $("tabelBody").innerHTML = rows.length
      ? rows.map((p) => `<tr><td>${esc(p.id)}</td><td>${esc(p.nama_peminjam)}</td><td>${esc(p.nim)}</td><td>${esc(p.nama_alat)}</td><td>${esc(p.tanggal_pinjam)}</td></tr>`).join("")
      : `<tr><td colspan="5" class="muted">Belum ada data peminjaman.</td></tr>`;
  } catch (e) {
    $("tabelBody").innerHTML = `<tr><td colspan="5" class="muted">Gagal memuat data. Pastikan server berjalan.</td></tr>`;
  }
}

async function loadBlocks() {
  try {
    const r = await getJSON("/api/blocks");
    const blocks = r.data || [];
    $("chain").innerHTML = blocks.map((b, i) => {
      const cls = blockBermasalah.has(b.index_block) ? "bad" : (blockBermasalah.size === 0 && verified ? "ok" : "");
      return (i > 0 ? `<div class="arrow">&rarr;</div>` : "") + `
        <div class="block ${cls}">
          <h3>Blok #${esc(b.index_block)}${b.index_block === 0 ? " (Genesis)" : ""}</h3>
          <dl>
            <dt>Peminjaman ID</dt><dd>${esc(b.peminjaman_id)}</dd>
            <dt>Timestamp</dt><dd>${esc(b.timestamp)}</dd>
            <dt>Data Hash</dt><dd>${esc(b.data_hash)}</dd>
            <dt>Prev Hash</dt><dd>${esc(b.prev_hash)}</dd>
            <dt>Hash</dt><dd>${esc(b.hash)}</dd>
          </dl>
        </div>`;
    }).join("");
  } catch (e) {
    $("chain").innerHTML = `<p class="muted">Gagal memuat blok.</p>`;
  }
}

let verified = false;

async function verifikasi() {
  const btn = $("btnVerify");
  btn.disabled = true;
  try {
    const r = await getJSON("/api/verify");
    const badge = $("statusBadge");
    verified = true;
    blockBermasalah = new Set((r.masalah || []).map((m) => m.index_block));
    badge.textContent = r.status;
    badge.className = "badge " + (r.status === "VALID" ? "valid" : "manipulated");
    $("statusPesan").textContent = r.pesan || "";
    $("masalahList").innerHTML = (r.masalah || [])
      .map((m) => `<li><b>${esc(m.jenis_error)}</b> (Blok #${esc(m.index_block)}): ${esc(m.keterangan)}</li>`).join("");
    await loadBlocks();
  } catch (e) {
    $("statusPesan").textContent = "Gagal menghubungi server.";
  } finally {
    btn.disabled = false;
  }
}

async function submitPinjam(ev) {
  ev.preventDefault();
  const body = {
    nama_peminjam: $("nama_peminjam").value.trim(),
    nim: $("nim").value.trim(),
    nama_alat: $("nama_alat").value.trim(),
    tanggal_pinjam: $("tanggal_pinjam").value,
  };
  try {
    const res = await fetch(API + "/api/pinjam", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    const r = await res.json();
    $("formPesan").textContent = r.pesan || "";
    if (res.ok) {
      $("formPinjam").reset();
      verified = false;
      await Promise.all([loadPeminjaman(), loadBlocks()]);
    }
  } catch (e) {
    $("formPesan").textContent = "Gagal menghubungi server.";
  }
}

$("btnVerify").addEventListener("click", verifikasi);
$("formPinjam").addEventListener("submit", submitPinjam);
loadPeminjaman();
loadBlocks();