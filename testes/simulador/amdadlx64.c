/* amdadlx64.dll de mentira para testes. Usa as tabelas em C do ADLX SDK oficial,
   então o compilador garante a posição de cada função. */
#include <windows.h>
#include <stdio.h>
#include <string.h>
#include "SDK/Include/ADLX.h"
#include "SDK/Include/I3DSettings.h"
#include "SDK/Include/I3DSettings1.h"
#include "SDK/Include/I3DSettings2.h"
#include "SDK/Include/I3DSettings3.h"
#include "SDK/Include/IDisplays.h"
#include "SDK/Include/IGPUTuning1.h"
#include "SDK/Include/ISmartAccessMemory.h"
#include "SDK/Include/IDisplaySettings.h"
#define ARQ "C:\\amd-estado.bin"
static struct { int al,ch,bo,es,vs,fr,fps,ml,af,te,rsr,fm,fsr,fg,aa,fs; } E={0,1,0,1,1,0,60,0,1,0,0,0,0,0,2,0};
static void sal(void){ FILE*f=fopen(ARQ,"wb"); fwrite(&E,1,sizeof E,f); fclose(f); }
static void ler(void){ FILE*f=fopen(ARQ,"rb"); if(f){ if(fread(&E,1,sizeof E,f)){} fclose(f);} else sal(); }
static adlx_long ADLX_STD_CALL Ref(void*t){ return 1; }
static ADLX_RESULT ADLX_STD_CALL Sim(void*t, adlx_bool*b){ *b=1; return ADLX_OK; }
#define LIGA(N,c) static ADLX_RESULT ADLX_STD_CALL N##g(void*t,adlx_bool*b){ler();*b=E.c;return ADLX_OK;} static ADLX_RESULT ADLX_STD_CALL N##s(void*t,adlx_bool b){ E.c=b?1:0; sal(); return ADLX_OK;}
LIGA(Al,al) LIGA(Ch,ch) LIGA(Bo,bo) LIGA(Es,es) LIGA(Fr,fr) LIGA(Ml,ml) LIGA(Af,af) LIGA(Rs,rsr) LIGA(Fm,fm) LIGA(Fsr,fsr) LIGA(Fg,fg) LIGA(Fy,fs)
static ADLX_RESULT ADLX_STD_CALL Aag(void*t,ADLX_ANTI_ALIASING_MODE*m){ler();*m=E.aa;return ADLX_OK;}
static ADLX_RESULT ADLX_STD_CALL Aas(void*t,ADLX_ANTI_ALIASING_MODE m){E.aa=m;sal();return ADLX_OK;}
static ADLX_RESULT ADLX_STD_CALL AlS(void*t,adlx_bool b){ if(b&&E.ch) return ADLX_FAIL; return Als(t,b); }
static ADLX_RESULT ADLX_STD_CALL Vg(void*t,ADLX_WAIT_FOR_VERTICAL_REFRESH_MODE*m){ler();*m=E.vs;return ADLX_OK;}
static ADLX_RESULT ADLX_STD_CALL Vs(void*t,ADLX_WAIT_FOR_VERTICAL_REFRESH_MODE m){E.vs=m;sal();return ADLX_OK;}
static ADLX_RESULT ADLX_STD_CALL Tg(void*t,ADLX_TESSELLATION_MODE*m){ler();*m=E.te;return ADLX_OK;}
static ADLX_RESULT ADLX_STD_CALL Ts(void*t,ADLX_TESSELLATION_MODE m){E.te=m;sal();return ADLX_OK;}
static ADLX_RESULT ADLX_STD_CALL Fg(void*t,adlx_int*v){*v=E.fps;return ADLX_OK;}
static ADLX_RESULT ADLX_STD_CALL Fs(void*t,adlx_int v){ if(v<1||v>1000) return ADLX_INVALID_ARGS; E.fps=v;sal();return ADLX_OK;}
#define B .Acquire=(void*)Ref,.Release=(void*)Ref,.IsSupported=(void*)Sim
static IADLX3DAntiLagVtbl vAl={B,.IsEnabled=(void*)Alg,.SetEnabled=(void*)AlS}; static IADLX3DAntiLag oAl={&vAl};
static IADLX3DChillVtbl vCh={B,.IsEnabled=(void*)Chg,.SetEnabled=(void*)Chs}; static IADLX3DChill oCh={&vCh};
static IADLX3DBoostVtbl vBo={B,.IsEnabled=(void*)Bog,.SetEnabled=(void*)Bos}; static IADLX3DBoost oBo={&vBo};
static IADLX3DEnhancedSyncVtbl vEs={B,.IsEnabled=(void*)Esg,.SetEnabled=(void*)Ess}; static IADLX3DEnhancedSync oEs={&vEs};
static IADLX3DWaitForVerticalRefreshVtbl vV={B,.GetMode=(void*)Vg,.SetMode=(void*)Vs}; static IADLX3DWaitForVerticalRefresh oV={&vV};
static IADLX3DFrameRateTargetControlVtbl vF={B,.IsEnabled=(void*)Frg,.SetEnabled=(void*)Frs,.GetFPS=(void*)Fg,.SetFPS=(void*)Fs}; static IADLX3DFrameRateTargetControl oF={&vF};
static IADLX3DMorphologicalAntiAliasingVtbl vM={B,.IsEnabled=(void*)Mlg,.SetEnabled=(void*)Mls}; static IADLX3DMorphologicalAntiAliasing oM={&vM};
static IADLX3DAnisotropicFilteringVtbl vA={B,.IsEnabled=(void*)Afg,.SetEnabled=(void*)Afs}; static IADLX3DAnisotropicFiltering oA={&vA};
static IADLX3DTessellationVtbl vT={B,.GetMode=(void*)Tg,.SetMode=(void*)Ts}; static IADLX3DTessellation oT={&vT};
static IADLX3DRadeonSuperResolutionVtbl vR={B,.IsEnabled=(void*)Rsg,.SetEnabled=(void*)Rss}; static IADLX3DRadeonSuperResolution oR={&vR};
static IADLX3DAMDFluidMotionFramesVtbl vFm={B,.IsEnabled=(void*)Fmg,.SetEnabled=(void*)Fms}; static IADLX3DAMDFluidMotionFrames oFm={&vFm};
static IADLX3DFidelityFXSuperResolutionVtbl vFsr={B,.IsEnabled=(void*)Fsrg,.SetEnabled=(void*)Fsrs}; static IADLX3DFidelityFXSuperResolution oFsr={&vFsr};
static IADLX3DFidelityFXFrameGenUpgradeVtbl vFg={B,.IsEnabled=(void*)Fgg,.SetEnabled=(void*)Fgs}; static IADLX3DFidelityFXFrameGenUpgrade oFg={&vFg};
static IADLX3DAntiAliasingVtbl vAa={B,.GetMode=(void*)Aag,.SetMode=(void*)Aas}; static IADLX3DAntiAliasing oAa={&vAa};
static IADLXFreeSyncVtbl vFy={B,.IsEnabled=(void*)Fyg,.SetEnabled=(void*)Fys}; static IADLXDisplayFreeSync oFy={&vFy};
static ADLX_RESULT ADLX_STD_CALL Uid(void*t,adlx_size*i){*i=0xABCD1234;return ADLX_OK;}
static IADLXDisplayVtbl vDi={.Acquire=(void*)Ref,.Release=(void*)Ref,.UniqueId=(void*)Uid}; static IADLXDisplay oDi={&vDi};
static ADLX_RESULT ADLX_STD_CALL gFy(void*t,IADLXDisplay*d,void**p){ if(d!=&oDi) return ADLX_INVALID_ARGS; *p=&oFy; return ADLX_OK; }
static adlx_uint ADLX_STD_CALL TamD(void*t){return 1;}
static ADLX_RESULT ADLX_STD_CALL AtD(void*t,const adlx_uint i,IADLXDisplay**d){*d=&oDi;return ADLX_OK;}
static IADLXDisplayListVtbl vDl={.Acquire=(void*)Ref,.Release=(void*)Ref,.Size=(void*)TamD,.At_DisplayList=(void*)AtD}; static IADLXDisplayList oDl={&vDl};
static ADLX_RESULT ADLX_STD_CALL gDl(void*t,void**p){*p=&oDl;return ADLX_OK;}
static IADLXDisplayServicesVtbl vDs={.Acquire=(void*)Ref,.Release=(void*)Ref,.GetDisplays=(void*)gDl,.GetFreeSync=(void*)gFy}; static IADLXDisplayServices oDs={&vDs};
static ADLX_RESULT ADLX_STD_CALL Disp(void*t,void**p){*p=&oDs;return ADLX_OK;}
static ADLX_RESULT ADLX_STD_CALL Nao(void*t,adlx_bool*b){*b=0;return ADLX_OK;}
static IADLXSmartAccessMemoryVtbl vSam={B,.IsEnabled=(void*)Nao}; static IADLXSmartAccessMemory oSam={&vSam};
static ADLX_RESULT ADLX_STD_CALL gSam(void*t,IADLXGPU*g,void**p){*p=&oSam;return g?ADLX_OK:ADLX_INVALID_ARGS;}
static IADLXGPUTuningServices1 oTu; static ADLX_RESULT ADLX_STD_CALL QT(void*t,const wchar_t*i,void**p){ if(wcscmp(i,L"IADLXGPUTuningServices1")) return ADLX_UNKNOWN_INTERFACE; *p=&oTu; return ADLX_OK; }
static IADLXGPUTuningServices1Vtbl vTu={.Acquire=(void*)Ref,.Release=(void*)Ref,.QueryInterface=(void*)QT,.GetSmartAccessMemory=(void*)gSam};
static ADLX_RESULT ADLX_STD_CALL Tun(void*t,void**p){oTu.pVtbl=&vTu;*p=&oTu;return ADLX_OK;}
static ADLX_RESULT ADLX_STD_CALL Vram(void*t,adlx_uint*mb){*mb=t?16384:0;return ADLX_OK;}
static IADLXGPUVtbl vG={.Acquire=(void*)Ref,.Release=(void*)Ref,.TotalVRAM=(void*)Vram}; static IADLXGPU oG={&vG};
#define DA(N,o) static ADLX_RESULT ADLX_STD_CALL N(void*t,IADLXGPU*g,void**p){ if(g!=&oG) return ADLX_INVALID_ARGS; *p=&o; return ADLX_OK; }
DA(gAl,oAl) DA(gCh,oCh) DA(gBo,oBo) DA(gEs,oEs) DA(gV,oV) DA(gF,oF) DA(gM,oM) DA(gA,oA) DA(gT,oT)
static ADLX_RESULT ADLX_STD_CALL gR(void*t,void**p){*p=&oR;return ADLX_OK;}
static ADLX_RESULT ADLX_STD_CALL gFm(void*t,void**p){*p=&oFm;return ADLX_OK;}
DA(gFsr,oFsr) DA(gFg,oFg) DA(gAa,oAa)
static IADLX3DSettingsServices1 oS;
static IADLX3DSettingsServices3Vtbl vS3={.Acquire=(void*)Ref,.Release=(void*)Ref,.GetFidelityFXSuperResolution=(void*)gFsr,.GetFidelityFXFrameGenUpgrade=(void*)gFg}; static IADLX3DSettingsServices3 oS3={&vS3};
static ADLX_RESULT ADLX_STD_CALL QI(void*t,const wchar_t*i,void**p){ if(!wcscmp(i,L"IADLX3DSettingsServices3")){ *p=&oS3; return ADLX_OK; } if(wcscmp(i,L"IADLX3DSettingsServices1")) return ADLX_UNKNOWN_INTERFACE; *p=&oS; return ADLX_OK; }
static IADLX3DSettingsServices1Vtbl vS={.Acquire=(void*)Ref,.Release=(void*)Ref,.QueryInterface=(void*)QI,.GetAntiLag=(void*)gAl,.GetAntiAliasing=(void*)gAa,.GetChill=(void*)gCh,.GetBoost=(void*)gBo,.GetEnhancedSync=(void*)gEs,.GetWaitForVerticalRefresh=(void*)gV,.GetFrameRateTargetControl=(void*)gF,.GetMorphologicalAntiAliasing=(void*)gM,.GetAnisotropicFiltering=(void*)gA,.GetTessellation=(void*)gT,.GetRadeonSuperResolution=(void*)gR,.GetAMDFluidMotionFrames=(void*)gFm};
static adlx_uint ADLX_STD_CALL Tam(void*t){return 1;}
static ADLX_RESULT ADLX_STD_CALL At(void*t,const adlx_uint i,IADLXGPU**g){*g=&oG;return i==0?ADLX_OK:ADLX_FAIL;}
static IADLXGPUListVtbl vL={.Acquire=(void*)Ref,.Release=(void*)Ref,.Size=(void*)Tam,.At_GPUList=(void*)At}; static IADLXGPUList oL={&vL};
static ADLX_RESULT ADLX_STD_CALL Gpus(void*t,IADLXGPUList**l){*l=&oL;return ADLX_OK;}
static ADLX_RESULT ADLX_STD_CALL Serv(void*t,void**p){ oS.pVtbl=&vS; *p=&oS; return ADLX_OK; }
static IADLXSystemVtbl vSis={.GetGPUs=(void*)Gpus,.GetGPUTuningServices=(void*)Tun,.GetDisplaysServices=(void*)Disp,.Get3DSettingsServices=(void*)Serv}; static IADLXSystem oSis={&vSis};
__declspec(dllexport) ADLX_RESULT ADLX_CDECL_CALL ADLXInitialize(adlx_uint64 v, IADLXSystem**s){ if((v>>48)>1) return ADLX_BAD_VER; ler(); *s=&oSis; return ADLX_OK; }
