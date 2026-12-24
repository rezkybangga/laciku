<script setup>
import {computed} from "vue";
import {School, GraduationCap} from "lucide-vue-next";


const props=defineProps(["user","school","photo","logo","initials"]);
const schoolName=computed(()=>props.school.Name || props.user.School || "LaciKu");
function move(event){
  if(window.matchMedia("(prefers-reduced-motion: reduce)").matches)return;
  const frame=event.currentTarget;
  const bounds=frame.getBoundingClientRect();
  const norm=v=>Math.max(-1,Math.min(1,2*v-1));
  const x=norm((event.clientX-bounds.left)/bounds.width);
  const y=norm((event.clientY-bounds.top)/bounds.height);
  frame.style.setProperty("--pitch",(-y*10)+"deg");
  frame.style.setProperty("--yaw",(x*13)+"deg");
  frame.style.setProperty("--gx",(50+x*50)+"%");
  frame.style.setProperty("--gy",(50+y*50)+"%");
  frame.classList.add("moving");
}
function reset(e){e.currentTarget.classList.remove("moving")}
</script>

<template>
  <div class="badge-stage" @pointerenter="move" @pointermove="move" @pointerleave="reset"
    @pointercancel="reset" @pointerup="e=>{if(e.pointerType!=='mouse')reset(e)}">
    <div class="id-badge">
      <div class="badge-school">
        <GraduationCap aria-hidden="true"/>
        <span>{{schoolName}}</span>
      </div>
      <div class="photo-frame">
        <img v-if="photo" :src="photo" alt="Foto profil" class="id-photo" draggable="false">
        <div v-else class="monogram">{{initials}}</div>
      </div>
      <div class="badge-caption">
        <div class="identity">
          <strong>{{user.Name}}</strong>
          <span>{{user.Position||user.Role}}</span>
        </div>
        <div class="school-seal">
          <img v-if="logo" :src="logo" alt="Logo sekolah" draggable="false">
          <School v-else aria-label="Sekolah"/>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.badge-stage{
  width:100%;max-width:346px;aspect-ratio: 2/3;
  perspective:1050px;position:relative;align-self:start;justify-self:center;
  container-type:inline-size;touch-action:pan-y;user-select:none;
}
.id-badge {
  height:100%;position:relative;overflow:hidden;border-radius:8cqw;
  display:grid;grid-template-rows:21cqw 1fr auto;
  padding:0 3.5cqw;
  background:radial-gradient(ellipse at 100% 0%,#3567a7,transparent 60%),
    linear-gradient(145deg,#132f58 5%,#0e2445 72%,#163d73);
  box-shadow:0 14px 30px -10px #10284c50, inset 0 0 0 1px #ffffff47;
  transition:transform .5s cubic-bezier(.2,.8,.2,1),box-shadow .4s;
  transform:rotateX(0deg) rotateY(0deg);
  pointer-events:none;
}
.moving .id-badge{
  transform:rotateX(var(--pitch)) rotateY(var(--yaw)) translateZ(18px);
  box-shadow:0 22px 42px #11284932;
  transition:transform .14s ease-out,box-shadow .25s;
}
.id-badge::after{
  content:"";position:absolute;inset:0;border-radius:inherit;
  box-shadow:inset 0 0 0 1px #ffffff75;
  background:radial-gradient(circle at var(--gx,50%) var(--gy,50%),#fff5,transparent 52%);
  opacity:0;transition:opacity .3s;
}
.moving .id-badge::after{opacity:.75}
.badge-school,.badge-caption {
  display:flex;
  align-items:center;
  gap:3.5cqw;
  padding-inline:3cqw;
  color:white;
}
.badge-school{font-size:4.4cqw;font-weight:700;line-height:1.25}
.badge-school svg{width:8.5cqw;height:8.5cqw;color:#ffda83}
.badge-school span,.identity strong,.identity span {
  display:-webkit-box;
  -webkit-box-orient:vertical;
  -webkit-line-clamp:2;
  overflow:hidden;
  overflow-wrap:anywhere;
}
.photo-frame {
  min-height:0;
  position:relative;
  border-radius:5.5cqw;
  overflow:hidden;
  background:radial-gradient(circle at 52% 35%,#effaff,#b8d9ff 70%,#91b9ee);
}
.photo-frame::after {
  content:"";
  position:absolute;inset:0;
  border-radius:inherit;
  box-shadow:inset 0 0 0 1px #ffffff69;
}
.id-photo{width:100%;height:100%;position:absolute;inset:0;object-fit:cover;object-position:50% 24%}
.monogram {
  position:absolute;inset:0;
  display:grid;place-items:center;
  color:#163d73;font-weight:800;font-size:24cqw;letter-spacing:-1cqw;
  background:repeating-radial-gradient(circle at 50% 50%,transparent 0 33cqw,#ffffff73 33.2cqw 33.45cqw,transparent 33.6cqw 37cqw);
}
.monogram::before {
  content:"";position:absolute;width:55cqw;aspect-ratio:1;
  border-radius:50%;background:#ffffff42;border:1px solid #fff9;
  box-shadow:0 7px 25px #27559512;
  z-index:-1;
}
.monogram{isolation:isolate}
.badge-caption{justify-content:space-between;min-height:32cqw;padding-block:5cqw}
.identity{min-width:0}
.identity::before{content:"";display:block;width:10cqw;height:1cqw;background:#ffce64;border-radius:8px;margin-bottom:2.5cqw}
.identity strong{font-size:5.5cqw;line-height:1.22;letter-spacing:-.12cqw}
.identity span{color:#bee0ff;font-size:3.9cqw;font-weight:500;margin-top:1.5cqw;line-height:1.35}
.school-seal{
  flex:none;display:grid;place-items:center;
  width:18.5cqw;aspect-ratio:1;border-radius:50%;background:white;
  box-shadow:0 0 0 1cqw #ffffff26,0 0 0 1.3cqw #ffffff66;
}
.school-seal :is(img,svg){width:13cqw;height:13cqw;object-fit:contain;color:#163d73}
@media(prefers-reduced-motion:reduce){.moving .id-badge{transform:none}.moving .id-badge::after{opacity:0}}
</style>

