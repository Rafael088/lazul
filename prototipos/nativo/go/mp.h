// Declaraciones mínimas de la API en C de MediaPipe Tasks (libmediapipe, VERS_1.0),
// tomadas de las estructuras que usa el paquete de Python (mediapipe 1.3.0).
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

typedef struct {
  const char* model_asset_buffer;
  unsigned int model_asset_buffer_count;
  const char* model_asset_path;
  int file_descriptor;
  int delegate;            // 1 CPU, 2 GPU
  int host_environment;
  int host_system;
  const char* host_version;
  const char* ca_bundle_path;
  const char* app_id;
  const char* app_version;
  const char* npu_dispatch_library_dir;
  int cpu_num_threads;
  bool cpu_use_xnnpack;
  const char* gpu_cached_kernel_path;
  const char* gpu_serialized_model_dir;
  const char* gpu_model_token;
  int gpu_backend;
  size_t litert_runtime_handle;
  size_t litert_gpu_accelerator_handle;
  void* litert_runtime_context;
} MpBaseOptions;

typedef void (*MpHandCallback)(void*, int32_t, const char*, void*, void*, int64_t);

typedef struct {
  MpBaseOptions base_options;
  int running_mode;        // 1 IMAGE, 2 VIDEO, 3 LIVE_STREAM
  int num_hands;
  float min_hand_detection_confidence;
  float min_hand_presence_confidence;
  float min_tracking_confidence;
  MpHandCallback result_callback;
  void* result_callback_user_data;
} MpHandLandmarkerOptions;

typedef struct {
  float x, y, z;
  bool has_visibility;
  float visibility;
  bool has_presence;
  float presence;
  const char* name;
} MpNormalizedLandmark;

typedef struct {
  MpNormalizedLandmark* landmarks;
  uint32_t landmarks_count;
} MpNormalizedLandmarks;

typedef struct {
  void* handedness;
  uint32_t handedness_count;
  MpNormalizedLandmarks* hand_landmarks;
  uint32_t hand_landmarks_count;
  void* hand_world_landmarks;
  uint32_t hand_world_landmarks_count;
} MpHandLandmarkerResult;

int MpImageCreateFromUint8Data(int format, int width, int height, const uint8_t* data, int size, void** out, char** err);
void MpImageFree(void* image);
int MpHandLandmarkerCreate(MpHandLandmarkerOptions* opts, void** out, char** err);
int MpHandLandmarkerDetectForVideo(void* h, void* image, void* proc_opts, int64_t ts_ms, MpHandLandmarkerResult* res, char** err);
void MpHandLandmarkerCloseResult(MpHandLandmarkerResult* res);
int MpHandLandmarkerClose(void* h, char** err);
