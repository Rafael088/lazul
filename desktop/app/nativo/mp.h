// Declaraciones mínimas de la API en C de MediaPipe Tasks (libmediapipe,
// VERS_1.0), tomadas de las estructuras ctypes del paquete de Python
// mediapipe 1.3.0 (tasks/python/vision/hand_landmarker.py, pose_landmarker.py,
// components/containers/{category_c,landmark_c}.py, core/base_options_c.py).
// Solo tipos: las funciones se buscan con dlsym al cargar la librería.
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

typedef void (*MpResultCallback)(void*, int32_t, const char*, void*, void*, int64_t);

enum { MP_IMAGEN = 1, MP_VIDEO = 2 };  // running_mode (3 LIVE_STREAM no se usa)
enum { MP_SRGB = 1 };                  // formato de imagen: RGB intercalado, 8 bits

typedef struct {
  MpBaseOptions base_options;
  int running_mode;
  int num_hands;
  float min_hand_detection_confidence;
  float min_hand_presence_confidence;
  float min_tracking_confidence;
  MpResultCallback result_callback;
  void* result_callback_user_data;
} MpHandLandmarkerOptions;

typedef struct {
  MpBaseOptions base_options;
  int running_mode;
  int num_poses;
  float min_pose_detection_confidence;
  float min_pose_presence_confidence;
  float min_tracking_confidence;
  bool output_segmentation_masks;
  MpResultCallback result_callback;
  void* result_callback_user_data;
} MpPoseLandmarkerOptions;

typedef struct {
  int index;
  float score;
  const char* category_name;
  const char* display_name;
} MpCategory;

typedef struct {
  MpCategory* categories;
  uint32_t categories_count;
} MpCategories;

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
  MpCategories* handedness;
  uint32_t handedness_count;
  MpNormalizedLandmarks* hand_landmarks;
  uint32_t hand_landmarks_count;
  void* hand_world_landmarks;
  uint32_t hand_world_landmarks_count;
} MpHandLandmarkerResult;

typedef struct {
  void** segmentation_masks;
  uint32_t segmentation_masks_count;
  MpNormalizedLandmarks* pose_landmarks;
  uint32_t pose_landmarks_count;
  void* pose_world_landmarks;
  uint32_t pose_world_landmarks_count;
} MpPoseLandmarkerResult;
