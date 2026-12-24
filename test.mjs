import { chromium } from "@playwright/test";
import { spawn } from "node:child_process";
import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
const server = spawn(process.env.TEST_BINARY || "./laciku.exe", [], {
  windowsHide: true,
  env: { ...process.env, LACIKU_DB: ":memory:" },
  stdio: "inherit",
});
let browser;
try {
  browser = await chromium.launch({ channel: "chrome", headless: true });
  const p = await browser.newPage({ viewport: { width: 1366, height: 900 } });
  p.setDefaultTimeout(15000);
  p.on("pageerror", console.log);
  p.on("console", (msg) => console.log(msg.text()));
  const base = "http://127.0.0.1:18081";
  await p.goto(base);
  const click = async (name) =>
    p.getByRole("button", { name, exact: true }).last().click();
  const fill = async (name, v) =>
    p
      .getByLabel(name, { exact: false })
      .filter({ visible: true })
      .first()
      .fill(v);
  const wait = async (s) => p.getByText(s, { exact: true }).first().waitFor();
  await wait("Arsip Terbaru");
  await p.evaluate(() => document.fonts.ready);
  const checkFooter = async () => {
    const footer = p.locator("footer");
    assert.ok((await footer.innerText()).includes("@rezkybangga"));
    assert.equal(await footer.locator("a").getAttribute("href"), "tel:085942958582");
    assert.ok(await footer.evaluate(el => el.scrollWidth <= el.clientWidth));
  };
  await checkFooter();
  await p.screenshot({ path: "desktop.png" });
  await p.setViewportSize({ width: 390, height: 844 });
  await checkFooter();
  await p.screenshot({ path: "mobile.png" });
  await p.setViewportSize({ width: 1366, height: 900 });
  await click("Masuk");
  const account = async (email) => {
    await fill("Nama lengkap", "Ibu Rina");
    await fill("Asal sekolah", "SD Nusantara");
    await fill("Email", email);
    await p.locator("input[type=password]").fill("sample-pass-123");
  };
  await account("admin@example.test");
  await click("Buat Superadmin");
  await wait("Belum ada arsip.");
  await click("Lipat sidebar");
  await p.reload();
  await click("Perluas sidebar");
  await click("Profil Saya");
  assert.equal(await p.locator("main input").count(),0);
  await click("Edit Profil");
  await fill("Nama lengkap","Dibatalkan");
  await click("Batal");
  await p.locator(".profile-head h2").getByText("Ibu Rina").waitFor();
  await click("Edit Profil");
  await fill("Nomor telepon", "08123456789");
  await fill("Status / Jabatan","Guru Kelas VI");
  await fill("Job Desk","Mengajar matematika dan mendampingi pramuka");
  await fill("Tanggal lahir","1992-07-15");
  await fill("Alamat","Jl. Pendidikan No. 12, Bandung");
  await fill("NIP", "012345678901234567");
  await p.locator("select").selectOption("PPPK");
  const large={name:"foto.png",mimeType:"image/png",buffer:Buffer.concat([readFileSync("mobile.png"),Buffer.alloc(16*1024*1024)])};
  await p.locator("input[type=file]").setInputFiles(large);
  await p.getByText(/Dikompres ke JPG/).waitFor();
  await click("Simpan Profil");
  await wait("Profil berhasil diperbarui");
  await p.locator(".id-photo").evaluate(img=>img.decode());
  await wait("012345678901234567");
  assert.equal(await p.getByRole("dialog").count(),0);
  await p.route("**/api/photo?*",route=>route.fulfill({status:204}));
  await p.reload();
  await click("Profil Saya");
  await wait("012345678901234567");
  await wait("PPPK");
  await wait("Mengajar matematika dan mendampingi pramuka");
  await p.getByText("15 Juli 1992").waitFor();
  await p.evaluate(()=>document.fonts.ready);
  await p.screenshot({path:"profil-desktop.png",fullPage:true,animations:"disabled"});
  const card=p.locator(".badge-stage");
  assert.equal(await card.locator(".school-seal svg").count(),1);
  assert.equal(await card.locator('[aria-label="Kode QR identitas"]').count(),0);
  const box=await card.boundingBox();
  const yaw=()=>card.evaluate(el=>parseFloat(el.style.getPropertyValue("--yaw")));
  await p.mouse.move(box.x+12,box.y+20);
  assert.ok(await yaw()<0);
  await p.mouse.move(box.x+box.width-10,box.y+box.height-40);
  assert.ok(await yaw()>0);
  await p.waitForFunction(()=>getComputedStyle(document.querySelector(".id-badge")).transform.startsWith("matrix3d"));
  await p.screenshot({path:"profil-hover.png",animations:"disabled"});
  await p.mouse.move(5,5);
  await p.waitForFunction(()=>!document.querySelector(".moving")&&getComputedStyle(document.querySelector(".id-badge")).transform==="matrix(1, 0, 0, 1, 0, 0)");
  await p.setViewportSize({width:390,height:844});
  await p.waitForFunction(()=>getComputedStyle(document.querySelector("main")).marginLeft==="0px"); 
  assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
  await p.screenshot({path:"profil-mobile.png",fullPage:true});
  await p.unroute("**/api/photo?*");
  await click("Edit Profil");
  assert.ok(await p.locator(".profileEditor").evaluate(el=>el.scrollWidth<=el.clientWidth));
  assert.equal(await p.getByLabel("NIP",{exact:true}).inputValue(), "012345678901234567");
  await click("Batal");
  await p.setViewportSize({width:1366,height:900});
  await click("Semua Arsip");
  async function add() {
    await click("Tambah Arsip");
    await fill("Nama arsip", "Raport");
    await fill("Nomor surat", "12345");
    await p.locator("input[type=file]").setInputFiles(large);
    await p.getByText(/Dikompres ke JPG/).waitFor();
    await click("Tambah Arsip");
  }
  await add();
  await wait("Raport");
  await add();
  await wait("Gagal menyimpan. Pastikan nomor arsip unik, termasuk di Sampah.");
  await click("Tutup");
  await click("Detail arsip");
  await p.locator(".preview").evaluate(img=>img.decode());
  await click("Tutup");
  await click("Edit arsip");
  await fill("Nama arsip", "Rapor Siswa");
  await click("Simpan Perubahan");
  await wait("Rapor Siswa");
  await p.locator("input[placeholder^='Cari']").fill("zzzz");
  await wait("Tidak ada arsip yang cocok.");
  await p.locator("input[placeholder^='Cari']").fill("12345");
  await wait("Rapor Siswa");
  assert.equal((await p.request.get(base + "/api/archives/1")).status(), 200);
  const pdf=Buffer.concat([await p.pdf(),Buffer.alloc(16*1024*1024,32)]);
  await click("Edit arsip");
  await p.locator("input[type=file]").setInputFiles({name:"arsip.pdf",mimeType:"application/pdf",buffer:pdf});
  await click("Simpan Perubahan");
  await p.getByRole("dialog").waitFor({state:"hidden",timeout:12000});
  const downloaded=await p.request.get(base+"/api/archives/1?preview=1");
  assert.ok(downloaded.headers()["content-disposition"].startsWith("inline"));
  assert.ok(pdf.equals(await downloaded.body()));
  await click("Detail arsip");
  await p.locator("iframe").waitFor();
  await click("Tutup");
  await click("Pengguna");
  await click("Tambah Pengguna");
  await account("staff@example.test");
  await click("Tambah Pengguna");
  await wait("staff@example.test");
  const staff = await browser.newContext();
  const post = (url, form) =>
    staff.request.post(base + "/api/" + url, {
      form,
      headers: { "X-Laciku": "1" },
    });
  assert.equal((await staff.request.get(base + "/api/archives")).status(), 401);
  assert.equal(
    (
      await post("login", {
        Email: "staff@example.test",
        Password: "sample-pass-123",
      })
    ).status(),
    200,
  );
  assert.equal((await staff.request.get(base + "/api/users")).status(), 403);
  assert.equal(
    (
      await staff.request.delete(base + "/api/archives/1", {
        headers: { "X-Laciku": "1" },
      })
    ).status(),
    403,
  );
  const sp=await staff.newPage();
  await sp.goto(base);
  await sp.getByRole("button",{name:"Profil Saya"}).click();
  await sp.getByRole("button",{name:"Edit Profil"}).click();
  await sp.getByLabel("Status / Jabatan").fill("Kepala Sekolah");
  await sp.getByLabel("Job Desk").fill("Memimpin sekolah");
  await sp.getByRole("button",{name:"Simpan Profil"}).click();
  await sp.getByText("Memimpin sekolah").waitFor();
  await sp.getByRole("button",{name:"Pengguna"}).click();
  await sp.getByText("staff@example.test").waitFor();
  assert.equal(await sp.locator("tbody tr").count(),1);
  await sp.getByRole("button",{name:"Edit",exact:true}).click();
  await sp.getByLabel("Nama lengkap").fill("Petugas SD");
  await sp.getByRole("button",{name:"Simpan Perubahan"}).click();
  await sp.getByText("Petugas SD").first().waitFor();
  await sp.getByRole("button",{name:"Ganti Password"}).click();
  await sp.getByLabel("Kata sandi saat ini").fill("sample-pass-123");
  await sp.getByLabel("Kata sandi baru").fill("new-password-123");
  await sp.getByLabel("Konfirmasi kata sandi").fill("new-password-123");
  await sp.getByRole("button",{name:"Simpan Perubahan"}).click();
  await sp.getByText("Kata sandi berhasil diubah").waitFor({timeout:4000});
  await sp.getByRole("button",{name:"Profil SDM"}).click();
  await sp.getByRole("button",{name:"Lihat profil Ibu Rina"}).click();
  await sp.getByText("Pemilik profil belum membagikan data pribadi.").waitFor();
  assert.equal(await sp.getByText("012345678901234567").count(),0);
  await sp.keyboard.press("Escape");
  await click("Edit");
  await p.locator("select").selectOption("Pembaca");
  await click("Simpan Perubahan");
  await wait("Pembaca");
  assert.equal((await post("archives", { Title: "X" })).status(), 403);
  await click("Ganti Password");
  await fill("Kata sandi baru","reset-password-123");
  await fill("Konfirmasi kata sandi","reset-password-123");
  await click("Simpan Perubahan");
  await wait("Kata sandi berhasil diubah");
  assert.equal((await staff.request.get(base+"/api/archives")).status(),401);
  assert.equal((await post("login",{Email:"staff@example.test",Password:"reset-password-123"})).status(),200);
  await click("Profil SDM");
  await wait("Petugas SD");
  assert.equal(await p.locator(".gallery strong").first().innerText(),"Petugas SD");
  assert.equal(await p.locator(".gallery .member").count(),2);
  await p.screenshot({path:"sdm-test.png"});
  await click("Guru");
  assert.equal(await p.locator(".gallery .member").count(),1);
  await click("Semua");
  await p.getByLabel("Cari SDM").fill("pramuka");
  assert.equal(await p.locator(".gallery .member").count(),1);
  await p.locator(".gallery img").evaluate(img=>img.decode());
  await p.locator(".gallery img").click();
  await wait("012345678901234567");
  await wait("Mengajar matematika dan mendampingi pramuka");
  await click("Tutup profil");
  await p.getByLabel("Cari SDM").fill("");
  await p.setViewportSize({width:390,height:844});
  await p.waitForFunction(()=>getComputedStyle(document.querySelector("main")).marginLeft==="0px");
  await click("Lihat profil Petugas SD");
  await wait("Memimpin sekolah");
  await p.screenshot({path:"sdm-popup-test.png",animations:"disabled"});
  assert.ok(await p.locator("dialog").evaluate(el=>el.scrollWidth<=el.clientWidth));
  await click("Tutup profil");
  await p.setViewportSize({width:1366,height:900});
  await click("Profil Saya");
  await click("Edit Profil");
  await p.getByLabel(/Bagikan detail pribadi/).check();
  await click("Simpan Profil");
  await wait("Profil berhasil diperbarui");
  assert.equal((await (await staff.request.get(base+"/api/staff/1")).json()).NIP,"012345678901234567");
  await click("Dashboard");
  await click("Hapus arsip");
  await click("Hapus Arsip");
  await wait("Belum ada arsip.");
  await click("Sampah");
  await click("Pulihkan");
  await click("Pulihkan Arsip");
  await wait("Sampah kosong.");
  assert.ok(pdf.equals(await (await p.request.get(base+"/api/archives/1")).body()));
  await click("Dashboard");
  await click("Hapus arsip");
  await click("Hapus Arsip");
  await wait("Belum ada arsip.");
  await click("Sampah");
  await click("Hapus permanen");
  await click("Hapus Permanen");
  await wait("Sampah kosong.");
  await click("Identitas Sekolah");
  await fill("Nama sekolah","SD Contoh");
  await fill("NPSN","01234567");
  await fill("Kepala sekolah","Ibu Guru");
  await p.locator("input[type=file]").setInputFiles("mobile.png");
  await click("Simpan Identitas");
  await wait("Identitas sekolah berhasil disimpan");
  await p.reload();
  await wait("SD Contoh");
  await p.locator(".schoolLogo").evaluate(img=>img.decode());
  await click("Profil Saya");
  await p.locator(".school-seal img").evaluate(img=>img.decode());
  assert.equal(await p.locator(".school-seal img").getAttribute("src"), await p.locator(".schoolLogo").getAttribute("src"));
  await click("Identitas Sekolah");
  assert.equal(await p.getByLabel("NPSN").inputValue(),"01234567");
  await click("Riwayat Aktivitas");
  await p.getByText(/memulihkan arsip/).first().waitFor();
  await p.getByLabel("Cari aktivitas").fill("memulihkan");
  await p.waitForFunction(()=>document.querySelectorAll(".entry").length===1);
  await click("Notifikasi");
  await click("Tandai semua dibaca");
  await wait("0 belum dibaca");
  assert.ok((await (await staff.request.get(base+"/api/notifications")).json()).unread>0);
  await click("Keluar");
  await click("Keluar");
  await wait("Kata sandi");
  await fill("Email", "admin@example.test");
  await p.locator("input[type=password]").fill("sample-pass-123");
  await click("Masuk");
  await wait("Belum ada arsip.");
  await click("Tambah Arsip");
  await p.locator("input[type=file]").setInputFiles(["mobile.png","desktop.png"]);
  const codes=p.getByLabel("Kode arsip",{exact:true});
  await codes.nth(0).fill("A001");
  await codes.nth(1).fill("A001");
  await click("Unggah 2 Arsip");
  await wait("Tersimpan");
  await codes.nth(1).fill("A002");
  await click("Unggah 1 Arsip");
  await wait("2 arsip berhasil disimpan");
  assert.equal((await (await p.request.get(base+"/api/archives")).json()).length,2);
  await click("Notifikasi");
  await wait("2 belum dibaca");
  await click("Riwayat Aktivitas");
  await p.getByText(/menambahkan arsip/).first().waitFor();
  await p.getByRole("alert").waitFor({state:"hidden",timeout:5000});
  await p.screenshot({path:"history-test.png"});
  console.log("PASS");
} finally {
  await browser?.close();
  server.kill();
}




