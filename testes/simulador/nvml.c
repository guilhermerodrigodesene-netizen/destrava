/* nvml.dll de mentira: RTX com 12 GB, Resizable BAR desligado e placa em x8. */
#define E __declspec(dllexport) int
typedef struct { unsigned long long total, livre, usado; } M;
E nvmlInit_v2(void){return 0;} E nvmlShutdown(void){return 0;}
E nvmlDeviceGetHandleByIndex_v2(unsigned i, void**d){*d=(void*)0x77;return i?6:0;}
E nvmlDeviceGetMemoryInfo(void*d,M*m){if(d!=(void*)0x77)return 2;m->total=12282ull<<20;m->livre=m->total;m->usado=0;return 0;}
E nvmlDeviceGetBAR1MemoryInfo(void*d,M*m){m->total=256ull<<20;m->livre=m->total;m->usado=0;return 0;}
E nvmlDeviceGetCurrPcieLinkWidth(void*d,unsigned*n){*n=8;return 0;} E nvmlDeviceGetMaxPcieLinkWidth(void*d,unsigned*n){*n=16;return 0;}
E nvmlDeviceGetTemperature(void*d,int s,unsigned*n){*n=41;return s;}
