/* nvapi64.dll de mentira para testes, compilada com o nvapi.h oficial. */
#include <stdio.h>
#include <string.h>
#include <windows.h>
#include "nvapi_lite_salstart.h"
#include "sal_vazio.h"
#include "nvapi.h"
#define ARQ "C:\\nv-estado.bin"
typedef struct { NvU32 id, v, usr; } S;
static S disco[64], mem[64];
static void ler(S*d){ FILE*f=fopen(ARQ,"rb"); memset(d,0,sizeof disco); if(f){ if(fread(d,1,sizeof disco,f)){} fclose(f);} }
static S* achar(NvU32 id){ for(int i=0;i<64;i++) if(mem[i].id==id) return &mem[i]; return 0; }
static NvAPI_Status __cdecl Ok(void){ return NVAPI_OK; }
static NvAPI_Status __cdecl Criar(NvDRSSessionHandle*s){ *s=(NvDRSSessionHandle)0x51; return NVAPI_OK; }
static NvAPI_Status __cdecl Carregar(NvDRSSessionHandle s){ ler(mem); return NVAPI_OK; }
static NvAPI_Status __cdecl Salvar(NvDRSSessionHandle s){ FILE*f=fopen(ARQ,"wb"); if(!f) return NVAPI_ERROR; fwrite(mem,1,sizeof mem,f); fclose(f); return NVAPI_OK; }
static NvAPI_Status __cdecl Perfil(NvDRSSessionHandle s, NvDRSProfileHandle*p){ *p=(NvDRSProfileHandle)0x99; return s==(NvDRSSessionHandle)0x51?NVAPI_OK:NVAPI_INVALID_HANDLE; }
static NvAPI_Status __cdecl Get(NvDRSSessionHandle s, NvDRSProfileHandle p, NvU32 id, NVDRS_SETTING*x){
  if(p!=(NvDRSProfileHandle)0x99) return NVAPI_INVALID_HANDLE;
  if(x->version!=NVDRS_SETTING_VER) return NVAPI_INCOMPATIBLE_STRUCT_VERSION;
  S*e=achar(id);
  if(!e){ if(id==0x00A879CF){ x->settingType=NVDRS_DWORD_TYPE; x->settingLocation=NVDRS_BASE_PROFILE_LOCATION; x->isCurrentPredefined=1; x->u32CurrentValue=0x60925292; return NVAPI_OK;} return NVAPI_SETTING_NOT_FOUND; }
  x->settingId=id; x->settingType=NVDRS_DWORD_TYPE; x->settingLocation=NVDRS_CURRENT_PROFILE_LOCATION; x->isCurrentPredefined=0; x->u32CurrentValue=e->v; return NVAPI_OK; }
static NvAPI_Status __cdecl Set(NvDRSSessionHandle s, NvDRSProfileHandle p, NVDRS_SETTING*x){
  if(x->version!=NVDRS_SETTING_VER) return NVAPI_INCOMPATIBLE_STRUCT_VERSION;
  if(x->settingType!=NVDRS_DWORD_TYPE) return NVAPI_INVALID_ARGUMENT;
  S*e=achar(x->settingId); if(!e) e=achar(0); if(!e) return NVAPI_ERROR; e->id=x->settingId; e->v=x->u32CurrentValue; return NVAPI_OK; }
static NvAPI_Status __cdecl Del(NvDRSSessionHandle s, NvDRSProfileHandle p, NvU32 id){ S*e=achar(id); if(!e) return NVAPI_SETTING_NOT_FOUND; memset(e,0,sizeof *e); return NVAPI_OK; }
/* Igual ao driver real (visto numa RTX 4070, driver 621.x): as funções públicas
   respondem -160 para opções que não estão no NvApiDriverSettings.h. */
static int escondida(NvU32 id){ return id==0x0005F543||id==0x10835000||id==0x00634291||id==0xB0D384C0||id==0x00980880||id==0x00DD48FB; }
static NvAPI_Status __cdecl GetPub(NvDRSSessionHandle s, NvDRSProfileHandle p, NvU32 id, NVDRS_SETTING*x){ return escondida(id)?NVAPI_SETTING_NOT_FOUND:Get(s,p,id,x); }
static NvAPI_Status __cdecl SetPub(NvDRSSessionHandle s, NvDRSProfileHandle p, NVDRS_SETTING*x){ return escondida(x->settingId)?NVAPI_SETTING_NOT_FOUND:Set(s,p,x); }
static NvAPI_Status __cdecl DelPub(NvDRSSessionHandle s, NvDRSProfileHandle p, NvU32 id){ return escondida(id)?NVAPI_SETTING_NOT_FOUND:Del(s,p,id); }
static NvAPI_Status __cdecl GetC(NvDRSSessionHandle s, NvDRSProfileHandle p, NvU32 id, NVDRS_SETTING*x, NvU32*e){ if(!e) return NVAPI_INVALID_ARGUMENT; *e=0; return Get(s,p,id,x); }
static NvAPI_Status __cdecl SetC(NvDRSSessionHandle s, NvDRSProfileHandle p, NVDRS_SETTING*x, NvU32 a, NvU32 b){ return a||b?NVAPI_INVALID_ARGUMENT:Set(s,p,x); }
__declspec(dllexport) void* __cdecl nvapi_QueryInterface(NvU32 id){ switch(id){
 case 0x0150e828: case 0xdad9cff8: return Ok; case 0x0694d52e: return Criar; case 0x375dbd6b: return Carregar;
 case 0xfcbc7e14: return Salvar; case 0x617bff9f: return Perfil; case 0x73bf8338: return GetPub; case 0x577dd202: return SetPub; case 0xe4a26362: return DelPub;
 case 0xea99498d: return GetC; case 0x8a2cf5f5: return SetC; case 0xd20d29df: return Del; } return 0; }
