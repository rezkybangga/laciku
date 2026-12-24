<script setup>
import {computed,ref,onMounted,nextTick} from "vue";
import {Search,Users,X,ArrowUpRight,GraduationCap,School,ShieldCheck} from "lucide-vue-next";

const props=defineProps(["api","school","groups","initials","user"]);
const people=ref([]), query=ref(""), filter=ref("Semua"), selected=ref(null);
const loading=ref(true), error=ref(""), dialog=ref(null), opening=ref(false);
const order=["Kepala Sekolah","Guru","Staf"];
const photoURL=id=>"/api/staff/"+id+"/photo";
const normalize=s=>s?.trim().toLowerCase().replace(/\s+/g," ")||"";
function classify(p) {
  const title=normalize(p.Position);
  if(/^(?:(?:plt|plh)\.? )?(?:kepala sekolah|kepala sd|kepsek|kepala madrasah)\b/.test(title) ||
     (normalize(props.school.Principal) && normalize(props.school.Principal)===normalize(p.Name)))return order[0];
  if(/\b(guru|pengajar|wali kelas|pendidik)\b/.test(title))return order[1];
  return order[2];
}
async function load(){
  loading.value=true;error.value="";
  try{
    const records=await props.api("staff");
    people.value=records.map(p=>({...p,group:classify(p)})).sort((a,b)=>
      order.indexOf(a.group)-order.indexOf(b.group)||a.Name.localeCompare(b.Name,"id"));
  }catch(e){error.value=e.message}finally{loading.value=false}
}
onMounted(load);
const filtered=computed(()=>people.value.filter(p=>
  (filter.value==="Semua"||filter.value===p.group)&&
  normalize([p.Name,p.Position,p.JobDesk,p.group].join(" ")).includes(normalize(query.value))));
function position(p){
  if(p.group===order[0])return p.Position||p.group;
  return p.Position||"Jabatan belum diisi";
}
async function details(p){
  if(opening.value)return;
  opening.value=true;error.value="";
  try{
    const info=await props.api("staff/"+p.ID);
    selected.value={...p,...info};
    await nextTick();
    dialog.value?.showModal();
  }catch(e){error.value=e.message}finally{opening.value=false}
}
function value(k){
  const v=selected.value[k];
  if(k==="Birth"&&v)return new Date(v+"T12:00").toLocaleDateString("id-ID",{dateStyle:"long"});
  if(k==="Position")return position(selected.value);
  return v||"Belum diisi";
}
</script>
<template>
  <div class="directory">
    <div class="tools card">
      <div class="heading">
        <div class="tile c0"><Users/></div>
        <div><h3>Guru dan Staf</h3><p>{{school.Name||user.School||'Sekolah'}} · {{people.length}} orang</p></div>
      </div>
      <label class="lookup"><Search :size="18"/><input type="search" v-model="query" aria-label="Cari SDM" placeholder="Cari nama, jabatan, atau job desk"></label>
      <div class="choices">
        <button v-for="group in ['Semua',...order]" :key="group" :aria-pressed="filter===group" @click="filter=group">{{group}}</button>
      </div>
    </div>
    <p v-if="error" role="alert" class="empty">{{error}} <button class="link" @click="load">Coba lagi</button></p>
    <p v-else-if="loading" class="empty">Memuat profil…</p>
    <div v-else-if="!filtered.length" class="empty card">Tidak ada profil yang cocok.<button class="link" @click="query='';filter='Semua'">Tampilkan semua</button></div>
    <div v-else class="gallery">
      <button v-for="person in filtered" :key="person.ID" class="member card" :aria-label="'Lihat profil '+person.Name" @click="details(person)">
        <div class="picture">
          <img v-if="person.HasPhoto" :src="photoURL(person.ID)" :alt="person.Name" loading="lazy" @error="person.HasPhoto=false">
          <span v-else>{{initials(person.Name)}}</span>
          <b v-if="person.group===order[0]"><GraduationCap/>Kepala Sekolah</b>
        </div>
        <div class="caption">
          <div><strong>{{person.Name}}</strong><p>{{position(person)}}</p></div>
          <ArrowUpRight/>
        </div>
      </button>
    </div>
    <dialog ref="dialog" class="person-dialog" aria-label="Detail Profil SDM" @close="selected=null" @click.self="dialog.close()">
      <div v-if="selected" class="sheet">
        <div class="top"><h3>Detail Profil SDM</h3><button aria-label="Tutup profil" autofocus @click="dialog.close()"><X/></button></div>
        <div class="summary">
          <div class="picture"><img v-if="selected.HasPhoto" :src="photoURL(selected.ID)" :alt="selected.Name"><span v-else>{{initials(selected.Name)}}</span></div>
          <div>
            <h2>{{selected.Name}}</h2>
            <p>{{position(selected)}}</p>
            <p v-if="selected.School"><School :size="16"/>{{selected.School}}</p>
            <p v-if="selected.Role"><ShieldCheck :size="16"/>{{selected.Role}}</p>
          </div>
        </div>
        <div v-for="group in groups" :key="group.title" class="profile-info" v-show="!selected.Limited||group.title==='Kepegawaian'">
          <h3><span><component :is="group.icon" :size="20"/></span>{{group.title}}</h3>
          <dl>
            <template v-for="[key,label,icon] in group.rows" :key="key">
              <div v-if="!selected.Limited||key in selected" :class="{wide:key==='JobDesk'}">
                <dt><component :is="icon" :size="18"/>{{label}}</dt>
                <dd :class="{missing:!selected[key],mono:key==='NIP'}">{{value(key)}}</dd>
              </div>
            </template>
          </dl>
        </div>
        <p v-if="selected.Limited" class="privacy">Pemilik profil belum membagikan data pribadi.</p>
      </div>
    </dialog>
  </div>
</template>
<style scoped>
.directory{overflow-wrap:anywhere}
.tools{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:20px;padding:22px 24px;margin-bottom:22px}
.heading,.choices,.caption,.top,.summary,.summary p,.picture b{display:flex;align-items:center;gap:12px}
.heading p,.caption p,.privacy{font-size:13px;color:#667790;margin-top:4px}
.lookup{position:relative;width:min(355px,100%)}
.lookup svg{position:absolute;left:13px;top:50%;transform:translateY(-50%);color:#6a7d98}
.lookup input{padding-left:40px;margin:0}
.choices{width:100%;flex-wrap:wrap;gap:8px}
.choices button{background:#f2f5fa;border-radius:20px;padding:8px 14px;font-weight:650;font-size:12px;color:#536681}
.choices button[aria-pressed=true]{color:white;background:var(--blue)}
.gallery{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(220px,100%),1fr));gap:20px}
.member{text-align:left;overflow:hidden;display:flex;flex-direction:column;padding:8px;transition:transform .2s,box-shadow .2s}
.member:hover,.member:focus-visible{transform:translateY(-3px);box-shadow:0 10px 30px #12366617;filter:none}
.picture{position:relative;width:100%;aspect-ratio:4/4.5;overflow:hidden;border-radius:12px;background:radial-gradient(circle,#ffffff66 32%,transparent 32.5%),linear-gradient(135deg,#e5f2ff,#b6d5ff);display:grid;place-items:center;color:#255da4;font-size:44px;font-weight:800}
.member:nth-child(3n+2) .picture{background-color:#ddf4ef;background-image:radial-gradient(circle,#ffffff66 32%,transparent 32.5%),linear-gradient(140deg,#ebf9f6,#afe6e0);color:#167873}
.member:nth-child(3n) .picture{background-image:radial-gradient(circle,#ffffff66 32%,transparent 32.5%),linear-gradient(140deg,#f1effe,#d0c8fd);color:#6256b2}
.picture img{position:absolute;width:100%;height:100%;object-fit:cover;object-position:center 22%}
.picture b{position:absolute;top:10px;left:10px;padding:6px 10px;border-radius:20px;background:#11274aef;color:white;font-size:11px;gap:6px}
.picture b svg{color:#ffdb85}
.caption,.top{justify-content:space-between;width:100%}
.caption{padding:14px 8px 9px}
.caption strong{font-size:15px}
.caption svg{color:var(--blue)}
.person-dialog{margin:auto;width:min(94vw,720px);max-height:92dvh;border-radius:20px;overflow:auto;color:#182941;background:white}
.person-dialog[open]{animation:enter .25s}
.person-dialog::backdrop{background:#091a3d80;backdrop-filter:blur(4px)}
.sheet{padding-bottom:14px}
.top{padding:16px 24px;background:white;position:sticky;top:0;z-index:1;border-bottom:1px solid var(--line)}
.top button{padding:7px;border-radius:50%;background:#f1f5fa}
.summary{background:linear-gradient(115deg,#e8f2ff,#f6faff);padding:20px 26px;gap:20px}
.summary .picture{width:105px;flex:none;box-shadow:0 0 0 3px white}
.summary h2{font-size:22px}
.summary p{color:#425975;font-size:13px;margin-top:7px;gap:6px}
.wide{grid-column:1/-1}
.privacy{padding:0 24px 12px}
@media(max-width:600px){
.tools{padding:15px;gap:14px}.choices button{padding:7px 10px;font-size:11px}
.lookup{width:100%}.gallery{grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}
.member{padding:5px}.picture{font-size:28px}.picture b{font-size:9px;left:4px;top:5px;padding:4px 6px}.picture b svg{width:13px}
.caption{padding:10px 5px;gap:4px}.caption strong{font-size:13px}.caption p{font-size:11px}.caption svg{display:none}
.summary{padding:15px;gap:12px}.summary .picture{width:80px}.summary h2{font-size:18px}
}
</style>
