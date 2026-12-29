/* powrprof.dll de mentira: Windows 11 que só mostra o plano Equilibrado. */
#include <windows.h>
#include <powrprof.h>
#include <stdio.h>
#define ARQ "C:\\energia-estado.bin"
static const GUID EQ={0x381b4222,0xf694,0x41f0,{0x96,0x85,0xff,0x5b,0xb2,0x60,0xdf,0x2e}},
 AL={0x8c5e7fda,0xe8bf,0x4a96,{0x9a,0x85,0xa6,0xe2,0x3a,0x8c,0x63,0x5c}}, MA={0xe9a42b02,0xd5df,0x448d,{0xaa,0x00,0x03,0xf1,0x47,0x49,0xeb,0x61}},
 PCIE={0xee12f906,0xd277,0x404b,{0xb6,0xda,0xe5,0xfa,0x1a,0x57,0x6d,0xf5}}, USB={0x48e6b7a6,0x50f5,0x4782,{0xa5,0xd4,0x53,0xbb,0x8f,0x07,0xe2,0x26}}, DISCO={0x6738e2c4,0xe8a5,0x4a42,{0xb1,0x6a,0xe0,0x40,0xe7,0x69,0x75,0x6e}};
static struct { int ativo, tem[3]; GUID modo; DWORD v[3][3]; } E;
static void sal(void){ FILE*f=fopen(ARQ,"wb"); fwrite(&E,1,sizeof E,f); fclose(f); }
static void ler(void){ FILE*f=fopen(ARQ,"rb"); if(f){ if(fread(&E,1,sizeof E,f)){} fclose(f); return; }
  memset(&E,0,sizeof E); E.tem[0]=1; for(int i=0;i<3;i++){ E.v[i][0]=i?0:1; E.v[i][1]=1; E.v[i][2]=i==2?0:1200; } sal(); }
static int qual(const GUID*g){ return IsEqualGUID(g,&EQ)?0:IsEqualGUID(g,&AL)?1:IsEqualGUID(g,&MA)?2:-1; }
static int op(const GUID*g){ return IsEqualGUID(g,&PCIE)?0:IsEqualGUID(g,&USB)?1:IsEqualGUID(g,&DISCO)?2:-1; }
DWORD WINAPI PowerGetActiveScheme(HKEY k, GUID**p){ ler(); *p=LocalAlloc(0,sizeof(GUID)); **p=*(E.ativo==0?&EQ:E.ativo==1?&AL:&MA); return 0; }
DWORD WINAPI PowerSetActiveScheme(HKEY k, CONST GUID*g){ ler(); int i=qual(g); if(i<0||!E.tem[i]) return ERROR_FILE_NOT_FOUND; E.ativo=i; sal(); return 0; }
DWORD WINAPI PowerReadFriendlyName(HKEY k, CONST GUID*p, CONST GUID*s, CONST GUID*o, PUCHAR b, LPDWORD n){ ler(); int i=qual(p); if(i<0||!E.tem[i]) return ERROR_FILE_NOT_FOUND; *n=20; return 0; }
DWORD WINAPI PowerDuplicateScheme(HKEY k, CONST GUID*de, GUID**para){ ler(); int i=qual(de); if(i<0||!*para) return ERROR_INVALID_PARAMETER; if(qual(*para)!=i||E.tem[i]) return ERROR_ALREADY_EXISTS; E.tem[i]=1; sal(); return 0; }
DWORD WINAPI PowerReadACValueIndex(HKEY k, CONST GUID*p, CONST GUID*s, CONST GUID*o, LPDWORD v){ ler(); int i=qual(p),j=op(o); if(i<0||j<0||!s) return ERROR_FILE_NOT_FOUND; *v=E.v[i][j]; return 0; }
DWORD WINAPI PowerWriteACValueIndex(HKEY k, CONST GUID*p, CONST GUID*s, CONST GUID*o, DWORD v){ ler(); int i=qual(p),j=op(o); if(i<0||j<0||!s) return ERROR_FILE_NOT_FOUND; E.v[i][j]=v; sal(); return 0; }
__declspec(dllexport) DWORD WINAPI PowerGetActualOverlayScheme(GUID*g){ ler(); *g=E.modo; return 0; }
__declspec(dllexport) DWORD WINAPI PowerSetActiveOverlayScheme(GUID g){ ler(); E.modo=g; sal(); return 0; }
__declspec(dllexport) DWORD WINAPI PowerRegisterSuspendResumeNotification(DWORD f,HANDLE h,PHPOWERNOTIFY r){ *r=(void*)1; return 0; }
