const MB = 1024 * 1024;
export const size = file => (file.size/MB).toFixed(2) + " MB";

export async function prepareUpload(file, profile, online=false) {
  if (!profile && file.type==="application/pdf") {
    const limit=online?4:50;
    if (file.size>limit*MB) throw Error("PDF melebihi batas "+limit+" MB.");
    return file;
  }
  if (!["image/jpeg","image/png"].includes(file.type)) throw Error("Format berkas tidak didukung.");
  const target=(profile?2:online?4:15)*MB;
  if (file.size<=target) return file;
  const image=await createImageBitmap(file);
  try {
    const canvas=document.createElement("canvas");
    const ctx=canvas.getContext("2d");
    let scale=Math.min(1,(profile?1800:6000)/Math.max(image.width,image.height));
    while(scale*Math.max(image.width,image.height)>=256) {
      canvas.width=Math.max(1,Math.round(image.width*scale));
      canvas.height=Math.max(1,Math.round(image.height*scale));
      ctx.fillStyle="#fff";
      ctx.fillRect(0,0,canvas.width,canvas.height);
      ctx.drawImage(image,0,0,canvas.width,canvas.height);
      for(const quality of [0.94,0.85,0.75]){
        const blob=await new Promise(done=>canvas.toBlob(done,"image/jpeg",quality));
        if(blob && blob.size<=target) return new File([blob],file.name.replace(/\.[^.]+$/,"")+".jpg",{type:"image/jpeg"});
      }
      scale*=0.75;
    }
    throw Error("Gambar gagal dikompres. Pilih gambar lain.");
  } finally {image.close();}
}
