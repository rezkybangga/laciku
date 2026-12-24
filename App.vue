<script setup>
import { ref, computed, onMounted, watch } from "vue";
import {prepareUpload, size} from "./compress";
import ProfileBadge from "./ProfileBadge.vue";
import StaffDirectory from "./StaffDirectory.vue";
import {
  ChevronsLeft, ChevronsRight, KeyRound, Bell, History, School, RotateCcw, CheckCheck, CloudUpload,
  LayoutDashboard,
  Phone,
  Mail, MapPin, BriefcaseBusiness, IdCard, ShieldCheck, Landmark, Copy,
  FolderOpen,
  Inbox,
  Send,
  Files,
  Users,
  UserRound,
  Menu,
  LogIn,
  LogOut,
  Plus,
  ArrowRight,
  CalendarDays,
  Search,
  X,
  CheckCircle2,
  CircleAlert,
  Download,
  Pencil,
  Trash2,
  ChevronRight,
  FileText,
  GraduationCap,
  BookOpen,
  Archive,
  Layers,
  ChevronLeft,
  Eye,
  EyeOff,
  FolderClosed,
  Info,
  Image as Photo,
} from "lucide-vue-next";
const collapsed=ref(localStorage.getItem("sidebar")==="mini");
watch(collapsed,v=>localStorage.setItem("sidebar",v?"mini":"full"));
const uploadNote=ref("");
const compressing=ref(false);
let uploadVersion=0;
const cats = [
  "Surat Masuk",
  "Surat Keluar",
  "Kepegawaian",
  "Kurikulum",
  "Lainnya",
];
const icons = [Inbox, Send, Users, BookOpen, FolderClosed];
const roles = ["Superadmin", "Petugas", "Pembaca"];
const now = new Date();
const iso = (i = 0) =>
  new Date(Date.now() - 86400000 * i - now.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 10);
const fmt = (date, long = false) =>
  new Date(date + "T12:00").toLocaleDateString("id-ID", {
    day: "numeric",
    month: long ? "long" : "short",
    year: "numeric",
    weekday: long ? "long" : undefined,
  });
const sample = [
  "Undangan Rapat Koordinasi Kepala Sekolah",
  "Surat Tugas Guru Pendamping",
  "SK Pembagian Tugas Mengajar",
  "Jadwal Pelajaran Semester Ganjil",
  "Laporan Inventaris Barang Sekolah",
  "Pemberitahuan Libur Semester",
  "Permohonan Kunjungan Perpustakaan",
  "Daftar Hadir Guru",
  "Kalender Pendidikan",
  "Undangan Kegiatan Pramuka",
  "Surat Keterangan Aktif Siswa",
  "Edaran Dinas Pendidikan",
].map((Title, i) => ({
  Title,
  ID: i + 1,
  Code:
    ["005", "094", "800", "421", "028"][i % 5] +
    "/" +
    (128 - i) +
    "/SD/" +
    now.getFullYear(),
  Date: iso(i),
  Owner: ["Rina Wati", "Budi Santoso", "Siti Aminah"][i % 3],
  Category: cats[i === 11 ? 0 : i % 5],
  Filename: Title + ".pdf",
  Note: "Contoh arsip sekolah.",
}));
const user = ref(null),
  setup = ref(false),
  ready = ref(false),
  archives = ref([]),
  users = ref([]),
  page = ref("Dashboard"),
  modal = ref(""),
  form = ref({}),
  file = ref(null),
  search = ref(""),
  category = ref(""),
  number = ref(1),
  mobile = ref(false),
  toast = ref(null),
  busy = ref(false),
  photo = ref(""),
  show = ref(false),
  preview = ref("");
const demo = computed(() => !user.value);
const previewOnly=ref(false), online=ref(false);
const school=ref({}), trash=ref([]), historyRows=ref([]), more=ref(false), inbox=ref({items:[],unread:0,last:0});
const batch=ref([]),progress=ref("");
const stamp=d=>new Date(d).toLocaleString("id-ID",{dateStyle:"medium",timeStyle:"short"});
const logo=computed(()=>school.value.HasLogo?"/api/school/logo?v="+encodeURIComponent(school.value.UpdatedAt):"");
const trashRows=computed(()=>trash.value.filter(a=>[a.Title,a.Code,a.Category].join(" ").toLowerCase().includes(search.value.trim().toLowerCase())));
let historyRequest=0, notificationRequest=0;
async function refreshInbox(){
  if(!user.value)return;
  const n=++notificationRequest;
  const data=await api("notifications");
  if(user.value&&n===notificationRequest)inbox.value=data;
}
async function markRead(){
  try{await api("notifications/read",{ID:inbox.value.items[0].ID});await refreshInbox()}
  catch(e){notify(e.message,true)}
}
async function historyPage(next=false){
  const n=++historyRequest;
  try{
    const before=next?historyRows.value.at(-1).ID:"";
    const result=await api("history?q="+encodeURIComponent(search.value)+"&before="+before);
    if(n!==historyRequest||!admin.value)return;
    more.value=result.length>50;
    historyRows.value=[...(next?historyRows.value:[]),...result.slice(0,50)];
  }catch(e){notify(e.message,true)}
}
let timer;
watch(search,()=>{
  clearTimeout(timer);
  if(page.value==="Riwayat Aktivitas")timer=setTimeout(()=>historyPage(),300);
});
setInterval(()=>{if(user.value&&!document.hidden)refreshInbox().catch(()=>{})},30000);
const admin = computed(() => user.value?.Role === "Superadmin");
const editor = computed(() => user.value?.Role !== "Pembaca");
const rows = computed(() => (demo.value ? sample : archives.value));
const count = (c) => rows.value.filter((a) => a.Category === c).length;
const stats = computed(() => [
  ["Total Arsip", rows.value.length, Layers, ""],
  [cats[0], count(cats[0]), Inbox, cats[0]],
  [cats[1], count(cats[1]), Send, cats[1]],
  [
    "Arsip Lainnya",
    rows.value.length - count(cats[0]) - count(cats[1]),
    Files,
    "other",
  ],
]);
const home = computed(() => page.value === "Dashboard");
const filtered = computed(() =>
  rows.value.filter(
    (a) =>
      (!category.value ||
        (category.value === "other"
          ? !cats.slice(0, 2).includes(a.Category)
          : category.value === a.Category)) &&
      [a.Title, a.Code, a.Owner]
        .join(" ")
        .toLowerCase()
        .includes(search.value.toLowerCase().trim()),
  ),
);
const visible = computed(() =>
  home.value
    ? rows.value.slice(0, 5)
    : filtered.value.slice(8 * (number.value - 1), 8 * number.value),
);
watch([category, search], () => (number.value = 1));
const initials = (n) =>
  n
    ?.split(/\s+/)
    .slice(0, 2)
    .map((x) => x[0])
    .join("")
    .toUpperCase();
let timeout;
function notify(msg, bad = false) {
  clearTimeout(timeout);
  toast.value = { msg, bad, key: Date.now() };
  timeout = setTimeout(() => (toast.value = null), 3800);
}
async function api(path, data, method) {
  const opt = {
    method: method || (data ? "POST" : "GET"),
    headers: { "X-Laciku": "1" },
  };
  if (data) {
    const body = new FormData();
    for (const [k, v] of Object.entries(data)) if (v != null) body.append(k, v);
    opt.body = body;
  }
  const res = await fetch("/api/" + path, opt);
  if(res.status===413)throw Error("Berkas terlalu besar untuk unggahan ini.");
  if (res.status === 204) return;
  const obj = await res.json();
  if (!res.ok) {
    if (res.status === 401 && user.value) {
      reset();
      open("Masuk");
    }
    throw Error(obj.error || "Permintaan gagal");
  }
  return obj;
}
async function load() {
  const state = await api("state");
  previewOnly.value=!!state.preview;
  online.value=!!state.online;
  if(previewOnly.value)return;
  setup.value = state.setup;
  user.value = state.user;
  if (user.value) {
    photo.value = "/api/photo?t=" + Date.now();
    archives.value = await api("archives");
    school.value=await api("school");
    await refreshInbox();
  } else if (!setup.value) open("Masuk");
}
onMounted(async () => {
  try {
    await load();
  } catch (e) {
    notify(e.message, true);
  } finally {
    ready.value = true;
  }
});
function reset() {
  school.value={};inbox.value={items:[],unread:0,last:0};trash.value=[];historyRows.value=[];
  user.value = null;
  archives.value = [];
  users.value = [];
  photo.value = "";
  go("Dashboard");
  close();
}
function close() {
  if (modal.value === "Keluar" && ["Profil Saya","Identitas Sekolah"].includes(page.value)) {
    modal.value = "";
    return;
  }
  modal.value = "";
  batch.value=[];progress.value="";
  uploadVersion++;
  uploadNote.value="";
  compressing.value=false;
  form.value = {};
  file.value = null;
  if (preview.value) URL.revokeObjectURL(preview.value);
  preview.value = "";
}
function open(name, data = {}) {
  mobile.value = false;
  if (name === "Keluar") {
    modal.value = name;
    return;
  }
  close();
  show.value = false;
  form.value = { ...data };
  modal.value = name;
}
function login() {
  if(previewOnly.value){notify("Mode pratinjau. Database online belum terhubung.");return}
  open(setup.value ? "Buat Superadmin" : "Masuk");
}
async function go(p, c = "") {
  mobile.value = false;
  if (demo.value && ["Profil Saya", "Pengguna","Profil SDM"].includes(p)) return login();
  if (["Profil Saya","Identitas Sekolah"].includes(page.value) && p !== page.value) close();
  page.value = p;
  category.value = c;
  search.value = "";
  number.value = 1;
  try{
    if(p==="Riwayat Aktivitas"){historyRows.value=[];more.value=false;await historyPage()}
    if(p==="Sampah")trash.value=await api("trash");
    if(p==="Notifikasi")await refreshInbox();
    if(p==="Identitas Sekolah"){
      close();form.value={...school.value,Name:school.value.Name||user.value.School};
    }
  }catch(e){notify(e.message,true)}
  if (p === "Pengguna")
    try {
      users.value = admin.value ? await api("users") : [user.value];
    } catch (e) {
      notify(e.message, true);
    }
  window.scrollTo(0, 0);
}
function add() {
  if (demo.value) return login();
  open("Tambah Arsip", {
    Category: cats.includes(category.value) ? category.value : cats[0],
    Date: iso(),
  });
}
async function choose(e) {
  const version=++uploadVersion;
  const input=e.target, raw=input.files[0];
  file.value=null;
  uploadNote.value="";
  if (preview.value) URL.revokeObjectURL(preview.value);
  preview.value="";
  compressing.value=!!raw;
  batch.value=[];
  if(input.multiple&&input.files.length>1){
    compressing.value=false;
    batch.value=Array.from(input.files,(source,i)=>({
      source,Title:source.name.replace(/\.[^.]+$/,""),Code:form.value.Code?form.value.Code+"-"+(i+1):"",error:"",done:false
    }));
    return;
  }
  if(!raw)return;
  try{
    const profile=["Profil Saya","Identitas Sekolah"].includes(page.value);
    const prepared=await prepareUpload(raw,profile,online.value);
    if(version!==uploadVersion)return;
    file.value=prepared;
    if(profile){preview.value=URL.createObjectURL(prepared);form.value.RemoveLogo=false}
    if(raw!==prepared) uploadNote.value="Dikompres ke JPG · "+size(raw)+" → "+size(prepared);
    else if(raw.size>15*1024*1024)uploadNote.value="PDF "+size(raw)+" · Dikompres otomatis saat disimpan tanpa mengubah isi.";
  }catch(err){
    if(version!==uploadVersion)return;
    input.value="";
    notify(err.name==="InvalidStateError"?"Gambar tidak dapat dibuka":err.message,true);
  }finally{if(version===uploadVersion)compressing.value=false;}
}
async function uploadBatch(){
  const list=batch.value;
  for(const [i,row] of list.entries()){
    if(row.done)continue;
    row.error="";
    progress.value="Mengunggah "+(i+1)+" / "+list.length;
    try{
      const File=await prepareUpload(row.source,false,online.value);
      await api("archives",{...form.value,Title:row.Title,Code:row.Code,File});
      row.done=true;
    }catch(e){if(!user.value)throw e;row.error=e.message}
  }
  progress.value="";
  const pending=list.filter(r=>!r.done).length;
  archives.value=await api("archives");
  number.value=1;
  if(pending){
    notify((list.length-pending)+" tersimpan, "+pending+" gagal. Periksa baris yang ditandai.",true);
  }else{
    close();notify(list.length+" arsip berhasil disimpan");
  }
}
async function submit() {
  if (busy.value || compressing.value || modal.value==="Detail Arsip") return;
  busy.value = true;
  const action = modal.value || page.value;
  const data = action === "Keluar" ? {} : { ...form.value, File: file.value };
  try {
    let msg = "Perubahan berhasil disimpan";
    if (["Masuk", "Buat Superadmin"].includes(action)) {
      user.value = await api("login", { ...data, setup: setup.value });
      setup.value = false;
      close();
      go("Dashboard");
      await load();
      msg = "Berhasil masuk ke LaciKu";
    } else if (action === "Keluar") {
      await api("logout", {});
      reset();
      login();
      msg = "Anda berhasil keluar";
    } else if(action==="Identitas Sekolah"){
      school.value=await api("school",data);
      await go("Identitas Sekolah");msg="Identitas sekolah berhasil disimpan";
    } else if(action==="Tambah Arsip"&&batch.value.length){
      await uploadBatch();return;
    } else if(["Pulihkan Arsip","Hapus Permanen"].includes(action)){
      if(action==="Pulihkan Arsip")await api("trash/"+data.ID+"/restore",{});
      else await api("trash/"+data.ID,null,"DELETE");
      close();
      trash.value=await api("trash");
      archives.value=await api("archives");
      msg=action==="Pulihkan Arsip"?"Arsip berhasil dipulihkan":"Arsip dihapus permanen";
    } else if (action === "Edit Profil") {
      user.value = await api("profile", data);
      photo.value = "/api/photo?t=" + Date.now();
      close();
      msg = "Profil berhasil diperbarui";
    } else if(action==="Ganti Password"){
      if(data.Password!==data.Confirm) throw Error("Konfirmasi kata sandi berbeda");
      await api("users/"+data.ID+"/password",data);
      close();
      msg="Kata sandi berhasil diubah";
    } else if (["Tambah Pengguna", "Edit Pengguna"].includes(action)) {
      const original=users.value.find(u=>u.ID===data.ID);
      const changes=original?Object.fromEntries(["Name","Email","School","Role"]
        .filter(key=>original[key]!==data[key]).map(key=>[key,data[key]])):data;
      const saved=await api(data.ID ? "users/" + data.ID : "users", changes);
      if(data.ID===user.value.ID)user.value=saved;
      close();
      await go("Pengguna");
      msg = "Data pengguna berhasil disimpan";
    } else {
      if (action === "Hapus Arsip") {
        await api("archives/" + data.ID, null, "DELETE");
        msg = "Arsip dipindahkan ke Sampah";
      } else {
        await api("archives", data);
        msg = "Arsip berhasil disimpan";
      }
      close();
      archives.value = await api("archives");
      number.value = 1;
    }
    notify(msg);
  } catch (e) {
    notify(e.message, true);
  } finally {
    busy.value = false;
    refreshInbox().catch(()=>{});
  }
}
const fields = [
  ["Name", "Nama lengkap"],
  ["School", "Asal sekolah"],
  ["Phone", "Nomor telepon", "tel"],
  ["Position", "Status / Jabatan"],
  ["Birth", "Tanggal lahir", "date"],
  ["NIP", "NIP"],
];
const profileGroups = [
  {title:"Informasi Pribadi",icon:UserRound,rows:[
    ["Birth","Tanggal lahir",CalendarDays],["Phone","Nomor telepon",Phone],
    ["Email","Email",Mail],["Address","Alamat",MapPin]
  ]},
  {title:"Kepegawaian",icon:BriefcaseBusiness,rows:[
    ["School","Asal sekolah",School],["Position","Status / Jabatan",GraduationCap],
    ["NIP","Nomor Induk Pegawai (NIP)",IdCard],["ASN","Status ASN",Landmark],
    ["JobDesk","Job Desk",BookOpen]
  ]}
];
async function copyNip(){
  try {
    await navigator.clipboard.writeText(user.value.NIP);
    notify("NIP berhasil disalin");
  } catch { notify("Tidak dapat menyalin NIP. Silakan pilih nomornya secara manual.",true); }
}
</script>
<template>
  <div
    v-if="ready"
    @invalid.capture="notify('Periksa kembali isian formulir.', true)"
    @keydown.esc="
      modal && !busy && close();
      mobile = false;
    "
  >
    <div v-if="mobile" class="shade lg:hidden" @click="mobile = false"></div>
    <aside :class="{ expanded: mobile, mini:collapsed }">
      <div class="brand">
        <div class="logo"><Archive :size="25" stroke-width="2.4" /></div>
        <div>Laci<span>Ku</span></div>
        <button class="fold" :title="collapsed&&!mobile?'Perluas sidebar':'Lipat sidebar'" :aria-expanded="!collapsed||mobile" @click="mobile?mobile=false:collapsed=!collapsed"><ChevronsRight v-if="collapsed&&!mobile"/><ChevronsLeft v-else/></button>
      </div>
      <nav>
        <small>MENU UTAMA</small>
        <button title="Dashboard" :class="{ active: home }" @click="go('Dashboard')">
          <LayoutDashboard />Dashboard
        </button>
        <button
          title="Semua Arsip" :class="{ active: page === 'Semua Arsip' && !category }"
          @click="go('Semua Arsip')"
        >
          <FolderOpen />Semua Arsip
        </button>
        <button title="Profil SDM" :class="{active:page==='Profil SDM'}" @click="go('Profil SDM')">
          <IdCard/>Profil SDM
        </button>
        <small>KATEGORI ARSIP</small>
        <button
          v-for="(c, i) in cats"
          :key="c"
          :title="c"
          :class="{ active: category === c }"
          @click="go('Semua Arsip', c)"
        >
          <component :is="icons[i]" />{{ c }}
        </button>
        <template v-if="admin">
          <small>ADMINISTRASI</small>
          <button title="Sampah" :class="{active:page==='Sampah'}" @click="go('Sampah')"><Trash2/>Sampah</button>
          <button title="Riwayat Aktivitas" :class="{active:page==='Riwayat Aktivitas'}" @click="go('Riwayat Aktivitas')"><History/>Riwayat Aktivitas</button>
          <button title="Identitas Sekolah" :class="{active:page==='Identitas Sekolah'}" @click="go('Identitas Sekolah')"><School/>Identitas Sekolah</button>
        </template>
        <small>PENGATURAN</small>
        <button
          title="Profil Saya" :class="{ active: page === 'Profil Saya' }"
          @click="go('Profil Saya')"
        >
          <UserRound />Profil Saya
        </button>
        <button
          title="Pengguna"
          :class="{ active: page === 'Pengguna' }"
          @click="go('Pengguna')"
        >
          <Users />Pengguna
        </button>
      </nav>
      <div class="sidebottom">
        <div class="flex gap-3 items-center">
          <div class="avatar">
            <img
              v-if="photo"
              :src="photo"
              alt=""
              @error="photo = ''"
            /><template v-else>{{
              demo ? "TA" : initials(user.Name)
            }}</template>
          </div>
          <div class="min-w-0">
            <strong class="block truncate">{{
              demo ? "Tamu" : user.Name
            }}</strong
            ><span>{{ demo ? "Mode demo" : user.Role }}</span>
          </div>
          <button
            class="ml-auto"
            :aria-label="demo ? 'Masuk' : 'Keluar'"
            @click="demo ? login() : open('Keluar')"
          >
            <component :is="demo ? LogIn : LogOut" />
          </button>
        </div>
      </div>
    </aside>
    <main>
      <header>
        <button class="lg:hidden" aria-label="Menu" @click="mobile = true">
          <Menu />
        </button>
        <h1>{{ page }}</h1>
        <div class="ml-auto flex gap-5 items-center">
          <span class="date hidden sm:flex"
            ><CalendarDays :size="17" />{{ fmt(iso(), true) }}</span
          >
          <button v-if="user" title="Notifikasi" aria-label="Notifikasi" class="bell" @click="go('Notifikasi')"><Bell/><b v-if="inbox.unread">{{inbox.unread>99?'99+':inbox.unread}}</b></button>
          <button v-if="demo" class="outlinebtn" @click="login">
            <LogIn />Masuk
          </button>
          <button v-else class="schoolname" @click="go('Profil Saya')">
            <img v-if="logo" :src="logo" class="schoolLogo" alt="Logo sekolah"><GraduationCap v-else/><span class="truncate">{{ school.Name || user.School || "Profil Saya" }}</span>
          </button>
        </div>
      </header>
      <section>
        <template v-if="home">
          <div class="hero">
            <img src="./school.svg" alt="" />
            <div class="relative">
              <h2>
                Selamat datang{{
                  demo ? " di LaciKu" : ", " + user.Name.split(" ")[0]
                }}! <span>👋</span>
              </h2>
              <p>Kelola arsip sekolah Anda dengan mudah dan teratur.</p>
              <button v-if="editor" class="primary" @click="add">
                <Plus />Tambah Arsip</button
              ><button v-else class="primary" @click="go('Semua Arsip')">
                Lihat Arsip<ArrowRight />
              </button>
            </div>
          </div>
          <div class="stats">
            <button
              v-for="([label, n, icon, c], i) in stats"
              :key="label"
              class="card"
              @click="go('Semua Arsip', c)"
            >
              <div :class="'tile c' + i"><component :is="icon" /></div>
              <div>
                <p>{{ label }}</p>
                <b>{{ n }}</b>
              </div>
            </button>
          </div>
        </template>
        <div v-if="home || page === 'Semua Arsip'" class="card tablecard">
          <div class="bar">
            <h3>
              {{
                home
                  ? "Arsip Terbaru"
                  : category === "other"
                    ? "Arsip Lainnya"
                    : category || "Daftar Arsip"
              }}
            </h3>
            <button v-if="home" class="link" @click="go('Semua Arsip')">
              Lihat Semua <ArrowRight />
            </button>
            <button v-else-if="editor" class="primary" @click="add">
              <Plus />Tambah Arsip
            </button>
          </div>
          <div v-if="!home" class="filters flex gap-3 flex-wrap">
            <label class="relative flex-1"
              ><Search class="absolute top-3 left-3 text-slate-400" /><input
                style="padding-left: 40px"
                v-model="search"
                placeholder="Cari nama, nomor, atau petugas..."
            /></label>
            <select aria-label="Kategori" v-model="category">
              <option value="">Semua kategori</option>
              <option v-for="c in cats">{{ c }}</option>
              <option value="other">Selain surat</option>
            </select>
          </div>
          <div class="overflow-x-auto">
            <table>
              <thead>
                <tr>
                  <th>Nama Arsip</th>
                  <th>Kategori</th>
                  <th>Tanggal Arsip</th>
                  <th>Petugas</th>
                  <th class="text-center">Aksi</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="a in visible"
                  :key="a.ID"
                  @click="open('Detail Arsip', a)"
                >
                  <td>
                    <div class="flex items-center gap-3">
                      <div class="doc">
                        <FileText
                          v-if="a.Filename.toLowerCase().endsWith('.pdf')"
                        /><Photo v-else />
                      </div>
                      <div>
                        <strong>{{ a.Title }}</strong
                        ><code>{{ a.Code }}</code>
                      </div>
                    </div>
                  </td>
                  <td>
                    <span :class="'tag c' + (cats.indexOf(a.Category) + 1)">{{
                      a.Category
                    }}</span>
                  </td>
                  <td>{{ fmt(a.Date) }}</td>
                  <td>{{ a.Owner }}</td>
                  <td>
                    <div class="actions" @click.stop>
                      <button class="eye" title="Detail arsip" aria-label="Detail arsip" @click="open('Detail Arsip',a)"><Eye/></button>
                      <button v-if="editor&&!demo" title="Edit arsip" aria-label="Edit arsip" @click="open('Edit Arsip',a)"><Pencil/></button>
                      <button v-if="admin" title="Hapus arsip" aria-label="Hapus arsip" @click="open('Hapus Arsip',a)"><Trash2/></button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-if="!visible.length" class="empty">
            <FolderOpen :size="40" />{{
              rows.length ? "Tidak ada arsip yang cocok." : "Belum ada arsip."
            }}
          </div>
          <div v-if="!home" class="bar">
            <span>{{ filtered.length }} arsip</span>
            <div class="flex items-center gap-4">
              <button
                aria-label="Sebelumnya"
                :disabled="number === 1"
                @click="number--"
              >
                <ChevronLeft /></button
              >{{ number
              }}<button
                aria-label="Berikutnya"
                :disabled="number * 8 >= filtered.length"
                @click="number++"
              >
                <ChevronRight />
              </button>
            </div>
          </div>
        </div>
        <div v-else-if="page==='Riwayat Aktivitas'||page==='Notifikasi'" class="card stream">
          <div class="bar" v-if="page==='Notifikasi'">
            <h3>{{inbox.unread}} belum dibaca</h3>
            <button class="link" :disabled="!inbox.unread" @click="markRead"><CheckCheck/>Tandai semua dibaca</button>
          </div>
          <div class="bar" v-else>
            <input v-model="search" placeholder="Cari pengguna, aktivitas atau arsip…" aria-label="Cari aktivitas">
            <button class="link" @click="historyPage()"><RotateCcw/>Segarkan</button>
          </div>
          <div v-for="item in (page==='Notifikasi'?inbox.items:historyRows)" :key="item.ID" class="entry" :class="{unread:page==='Notifikasi'&&item.ID>inbox.last}">
            <div class="avatar">{{initials(item.Actor)}}</div>
            <div class="grow min-w-0"><strong>{{item.Actor}}</strong> {{item.Action}}<p v-if="item.Subject">{{item.Subject}}</p></div>
            <time>{{stamp(item.CreatedAt)}}</time>
          </div>
          <div class="empty" v-if="page==='Notifikasi'?!inbox.items.length:!historyRows.length">{{page==='Notifikasi'?'Belum ada notifikasi.':'Tidak ada aktivitas yang cocok.'}}</div>
          <div class="bar justify-center" v-if="page==='Riwayat Aktivitas'&&more"><button class="outlinebtn" @click="historyPage(true)">Muat lebih banyak</button></div>
          <p v-if="page==='Notifikasi'&&inbox.items.length===50" class="demo">Menampilkan 50 notifikasi terakhir.</p>
        </div>
        <div v-else-if="page==='Sampah'" class="card stream">
          <div class="bar"><h3>{{trash.length}} arsip di Sampah</h3><input v-model="search" placeholder="Cari arsip di Sampah…" aria-label="Cari di Sampah"></div>
          <p class="hint">Arsip di sini tetap tersimpan dan kodenya masih digunakan sampai dihapus permanen.</p>
          <div class="entry" v-for="a in trashRows" :key="a.ID">
            <div class="doc"><FileText/></div>
            <div class="grow min-w-0"><strong>{{a.Title}}</strong><code>{{a.Code}}</code><p>{{a.Category}} · Dibuang {{stamp(a.DeletedAt)}}</p></div>
            <div class="flex gap-4"><button class="link" @click="open('Pulihkan Arsip',a)"><RotateCcw/>Pulihkan</button><button class="link red" @click="open('Hapus Permanen',a)"><Trash2/>Hapus permanen</button></div>
          </div>
          <div v-if="!trashRows.length" class="empty"><Trash2/>{{trash.length?'Tidak ada hasil.':'Sampah kosong.'}}</div>
        </div>
        <form v-else-if="page==='Identitas Sekolah'" class="card profile" @submit.prevent="submit">
          <h3>Data Sekolah</h3>
          <div class="flex gap-5 items-center my-6">
            <div class="avatar big"><img v-if="(preview||logo)&&!form.RemoveLogo" style="object-fit:contain" :src="preview||logo" alt="Logo sekolah"><School v-else/></div>
            <div class="min-w-0">
              <label>Logo sekolah · JPG atau PNG<input type="file" :key="school.UpdatedAt" accept="image/jpeg,image/png" @change="choose"></label>
              <span class="uploadNote">{{compressing?'Mengompres logo…':uploadNote}}</span>
              <button type="button" v-if="logo&&!preview" class="link mt-2" @click="form.RemoveLogo=!form.RemoveLogo">{{form.RemoveLogo?'Batalkan penghapusan':'Hapus logo'}}</button>
            </div>
          </div>
          <div class="grid sm:grid-cols-2 gap-5">
            <label>Nama sekolah<input v-model="form.Name" required></label>
            <label>NPSN<input v-model="form.NPSN" inputmode="numeric" pattern="[0-9]{8}" title="Masukkan 8 angka" placeholder="8 angka"></label>
            <label>Kepala sekolah<input v-model="form.Principal"></label>
            <label>Nomor telepon<input type="tel" v-model="form.Phone"></label>
            <label>Email sekolah<input type="email" v-model="form.Email"></label>
            <label class="sm:col-span-2">Alamat sekolah<textarea v-model="form.Address"/></label>
          </div>
          <button class="primary mt-6" :disabled="busy||compressing">Simpan Identitas</button>
        </form>
        <StaffDirectory v-else-if="page==='Profil SDM'" :api="api" :school="school" :groups="profileGroups" :initials="initials" :user="user"/>
        <article v-else-if="page === 'Profil Saya'" class="profile-view">
            <div class="profile-cover"></div>
            <div class="profile-layout">
            <ProfileBadge :photo="photo" :logo="logo" :school="school" :user="user" :initials="initials(user.Name)" />
            <div class="profile-panels">
            <div class="profile-head">
            <div class="grow min-w-0">
              <div class="flex gap-3 flex-wrap items-center">
                <h2>{{ user.Name }}</h2>
                <span class="role-chip"><ShieldCheck :size="15"/>{{ user.Role }}</span>
              </div>
              <p><GraduationCap :size="18"/>{{ [user.Position,user.School].filter(Boolean).join(' · ') || user.Email }}</p>
            </div>
            <button class="primary" @click="open('Edit Profil',user)"><Pencil/>Edit Profil</button>
            </div>
            <div class="card profile-info" v-for="group in profileGroups" :key="group.title">
              <h3><span><component :is="group.icon" :size="20"/></span>{{ group.title }}</h3>
              <dl>
                <div v-for="[key,label,icon] in group.rows" :key="key" :style="key==='JobDesk'?{gridColumn:'1/-1'}:{}">
                  <dt><component :is="icon" :size="18"/>{{ label }}</dt>
                  <dd v-if="user[key]">
                    <span :class="{mono:key==='NIP',employment:key==='ASN'}">{{key==='Birth'?new Date(user.Birth+'T12:00').toLocaleDateString('id-ID',{dateStyle:'long'}):user[key]}}</span>
                    <button v-if="key==='NIP'" title="Salin NIP" aria-label="Salin NIP" @click="copyNip"><Copy/></button>
                  </dd>
                  <dd v-else class="missing">Belum diisi</dd>
                </div>
              </dl>
            </div>
          </div>
          </div>
        </article>
        <div v-else class="card tablecard">
          <div class="bar">
            <h3>Akun Pengguna</h3>
            <button v-if="admin"
              class="primary"
              @click="
                open('Tambah Pengguna', {
                  Role: 'Petugas',
                  School: user.School,
                })
              "
            >
              <Plus />Tambah Pengguna
            </button>
          </div>
          <div class="overflow-auto">
            <table>
              <thead>
                <tr>
                  <th>Nama</th>
                  <th>Email</th>
                  <th>Peran</th>
                  <th>Aksi</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="u in users">
                  <td>{{ u.Name }}</td>
                  <td>{{ u.Email }}</td>
                  <td>{{ u.Role }}</td>
                  <td>
                    <div class="flex flex-wrap gap-4">
                      <button class="link" @click="open('Edit Pengguna', u)"><Pencil/>Edit</button>
                      <button class="link" @click="open('Ganti Password',u)"><KeyRound/>Ganti Password</button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        <p v-if="previewOnly" class="demo"><Info/>Pratinjau dengan data contoh. Database online belum terhubung.</p>
        <p v-else-if="demo" class="demo">
          <Info />Data contoh ·
          {{ setup ? "Buat akun Superadmin pertama" : "Masuk" }} untuk mengelola
          arsip sekolah.
          <button class="link" @click="login">
            {{ setup ? "Mulai" : "Masuk" }}
          </button>
        </p>
      </section>
      <footer class="contact-footer">
        <strong>@rezkybangga</strong>
        <a href="tel:085942958582"><Phone :size="15" aria-hidden="true" />085942958582</a>
      </footer>
    </main>
    <div v-if="modal" class="shade" @click.self="!busy && close()">
      <form
        role="dialog"
        aria-modal="true"
        :aria-label="modal"
        class="dialog card"
        :class="{details:modal==='Detail Arsip'&&!demo,batch:batch.length,profileEditor:modal==='Edit Profil'}"
        @submit.prevent="submit"
      >
        <div class="flex justify-between items-center">
          <h3>{{ modal }}</h3>
          <button
            type="button"
            aria-label="Tutup"
            :disabled="busy"
            @click="close"
          >
            <X />
          </button>
        </div>
        <template v-if="modal === 'Edit Profil'">
          <div class="flex gap-5 items-center">
            <div class="avatar big">
              <img
                v-if="preview || photo"
                :src="preview || photo"
                alt=""
              /><template v-else>{{ initials(user.Name) }}</template>
            </div>
            <label class="min-w-0"
              >Foto profil · JPG atau PNG di atas 2 MB otomatis dikompres<input
                :key="photo"
                type="file"
                accept="image/jpeg,image/png"
                @change="choose"
            /><span class="uploadNote">{{compressing?'Mengompres gambar…':uploadNote}}</span></label>
          </div>
          <div class="grid sm:grid-cols-2 gap-5">
            <label v-for="[k, title, type] in fields"
              >{{ title
              }}<input
                v-model="form[k]"
                :type="type || 'text'"
                :required="k === 'Name'"
                :max="type === 'date' ? iso() : undefined"
            /></label>
            <label
              >Status ASN<select v-model="form.ASN">
                <option value="">Pilih status</option>
                <option>PNS</option>
                <option>PPPK</option>
                <option>Non-ASN</option>
              </select></label
            >
            <label
              >Email · {{ user.Role }}<input :value="user.Email" disabled
            /></label>
            <label class="sm:col-span-2"
              >Alamat<textarea v-model="form.Address" />
            </label>
            <label class="sm:col-span-2">Job Desk
              <textarea v-model="form.JobDesk" rows="3" placeholder="Contoh: Mengajar kelas VI, menyusun materi, dan mendampingi kegiatan pramuka."></textarea>
            </label>
            <label class="sm:col-span-2 share-profile">
              <input type="checkbox" v-model="form.SharePersonal">
              <span>Bagikan detail pribadi di Profil SDM
                <small>Izinkan pengguna lain yang masuk melihat alamat, telepon, email, tanggal lahir, NIP, dan peran akun. Anda dan Superadmin selalu dapat melihat profil lengkap.</small>
              </span>
            </label>
          </div>
          <div class="flex gap-3 justify-end">
            <button type="button" class="outlinebtn" :disabled="busy" @click="close">Batal</button>
            <button type="submit" class="primary" :disabled="busy||compressing">{{ busy?'Menyimpan…':'Simpan Profil' }}</button>
          </div>
        </template>
        <template v-else-if="modal === 'Detail Arsip'">
          <div>
            <h3>{{ form.Title }}</h3>
            <code>{{ form.Code }}</code>
          </div>
          <p>{{ form.Category }} · {{ fmt(form.Date) }} · {{ form.Owner }}</p>
          <p v-if="form.Note" class="whitespace-pre-wrap">{{ form.Note }}</p>
          <p class="flex items-center gap-2"><FileText />{{ form.Filename }}</p>
          <template v-if="!demo">
            <iframe v-if="/\.pdf$/i.test(form.Filename)" title="Pratinjau PDF" :src="'/api/archives/'+form.ID+'?preview=1'"></iframe>
            <img v-else class="preview" alt="Pratinjau arsip" :src="'/api/archives/'+form.ID+'?preview=1'">
          </template>
          <button v-if="demo" type="button" class="primary" @click="login">
            {{ setup ? "Buat Superadmin" : "Masuk" }} untuk mengelola arsip
          </button>
          <div v-else class="flex flex-wrap gap-2">
            <a class="primary" :href="'/api/archives/' + form.ID"
              ><Download />Unduh</a
            ><button
              v-if="editor"
              type="button"
              class="outlinebtn"
              @click="open('Edit Arsip', form)"
            >
              <Pencil />Edit</button
            ><button
              type="button"
              v-if="admin"
              class="danger"
              @click="open('Hapus Arsip', form)"
            >
              <Trash2 />Hapus
            </button>
          </div>
        </template>
        <template v-else>
          <p v-if="modal === 'Keluar'">Keluar dari akun Anda?</p>
          <p v-else-if="modal === 'Hapus Arsip'">Pindahkan “{{form.Title}}” ke Sampah? Arsip dan lampirannya bisa dipulihkan.</p>
          <p v-else-if="modal==='Pulihkan Arsip'">Kembalikan “{{form.Title}}” beserta berkasnya ke {{form.Category}}?</p>
          <p v-else-if="modal==='Hapus Permanen'">Hapus “{{form.Title}}” beserta berkasnya secara permanen? Tindakan ini tidak dapat dibatalkan.</p>
          <template v-else-if="modal.endsWith('Arsip')">
            <template v-if="!batch.length"><label>Nama arsip<input v-model="form.Title" required /></label
            ><label
              >Nomor surat / kode arsip<input v-model="form.Code" required
            /></label></template>
            <label
              >Kategori<select :disabled="busy" v-model="form.Category">
                <option v-for="c in cats">{{ c }}</option>
              </select></label
            >
            <label
              >Tanggal arsip<input type="date" :disabled="busy" v-model="form.Date" required
            /></label>
            <label>Keterangan<textarea :disabled="busy" v-model="form.Note" /></label>
            <label
              ><span v-if="!form.ID" class="flex gap-2 items-center mb-2"><CloudUpload/>Pilih satu atau beberapa berkas</span>PDF (maks. {{online?4:50}} MB), JPG atau PNG · Kompresi gambar otomatis di atas {{online?4:15}} MB<input
                type="file"
                :multiple="!form.ID"
                :disabled="busy"
                accept="application/pdf,image/jpeg,image/png"
                :required="!form.ID"
                @change="choose"
              /><span class="uploadNote">{{compressing?'Mengompres gambar…':uploadNote}}</span><code v-if="form.ID&&!file"
                >Kosongkan untuk mempertahankan {{ form.Filename }}</code
              ></label
            >
            <template v-if="batch.length">
              <p>{{batch.length}} berkas · Satu arsip per berkas. Kategori, tanggal, dan keterangan berlaku untuk semua.</p>
              <fieldset v-for="(row,i) in batch" :key="i" class="batchRow" :disabled="busy||row.done">
                <legend>{{i+1}}. {{row.source.name}} · {{size(row.source)}}</legend>
                <div class="grid sm:grid-cols-2 gap-3">
                  <label>Nama arsip<input v-model="row.Title" required></label>
                  <label>Kode arsip<input v-model="row.Code" required></label>
                </div>
                <div v-if="row.done" class="uploadNote">Tersimpan</div>
                <div v-else-if="row.error" class="red mt-2">{{row.error}}</div>
              </fieldset>
            </template>
          </template>
          <template v-else-if="modal==='Ganti Password'">
            <p>{{form.Name}} · {{form.Email}}</p><input type="hidden" autocomplete="username" :value="form.Email">
            <label v-if="form.ID===user.ID">Kata sandi saat ini<input required v-model="form.Current" type="password" autocomplete="current-password"></label>
            <p v-else>Pengguna ini akan keluar dari semua perangkat setelah perubahan disimpan.</p>
            <label>Kata sandi baru<input required v-model="form.Password" minlength="8" type="password" autocomplete="new-password" placeholder="Minimal 8 karakter"></label>
            <label>Konfirmasi kata sandi<input required v-model="form.Confirm" minlength="8" type="password" autocomplete="new-password"></label>
          </template>
          <template v-else>
            <p v-if="modal === 'Buat Superadmin'">
              Siapkan akun pertama sekolah Anda. Arsip baru akan dimulai tanpa
              data contoh.
            </p>
            <label v-if="online && modal==='Buat Superadmin'">Kode aktivasi sekolah
              <input v-model="form.SetupKey" type="password" autocomplete="off" required minlength="24">
            </label>
            <template v-if="modal!=='Ganti Password'">
              <template v-if="modal !== 'Masuk'"
                ><label
                  >Nama lengkap<input v-model="form.Name" required /></label
                ><label
                  >Asal sekolah<input v-model="form.School" required /></label
              ></template>
              <label
                >Email<input
                  v-model.trim="form.Email"
                  type="email"
                  required
                  autocomplete="username"
              /></label>
              <label v-if="modal!=='Edit Pengguna'"
                >Kata sandi
                <div class="relative">
                  <input
                    v-model="form.Password"
                    :type="show ? 'text' : 'password'"
                    minlength="8"
                    required
                    placeholder="Minimal 8 karakter"
                    :autocomplete="
                      modal === 'Masuk' ? 'current-password' : 'new-password'
                    "
                  /><button
                    class="absolute right-3 top-3"
                    type="button"
                    aria-label="Tampilkan kata sandi"
                    @click="show = !show"
                  >
                    <component :is="show ? EyeOff : Eye" />
                  </button></div
              ></label>
            </template>
            <label v-if="admin && (modal === 'Tambah Pengguna' || (modal === 'Edit Pengguna' && form.ID!==user.ID))"
              >Peran<select v-model="form.Role">
                <option v-for="r in roles">{{ r }}</option>
              </select></label
            >
          </template>
          <button
            :disabled="busy||compressing"
            :class="modal.startsWith('Hapus') ? 'danger' : 'primary'"
          >
            {{
              busy
                ? progress||"Memproses…"
                : batch.length ? "Unggah "+batch.filter(r=>!r.done).length+" Arsip"
                : modal === "Edit Arsip" || modal === "Edit Pengguna" || modal === "Ganti Password"
                  ? "Simpan Perubahan"
                  : modal
            }}
          </button>
        </template>
      </form>
    </div>
    <div
      v-if="toast"
      role="alert"
      :key="toast.key"
      class="toast"
      :class="{ bad: toast.bad }"
    >
      <component :is="toast.bad ? CircleAlert : CheckCircle2" />{{ toast.msg }}
    </div>
  </div>
</template>



