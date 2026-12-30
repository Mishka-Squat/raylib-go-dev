//go:build !wasm

package rl

// The structs of 3D models hold pointers to arrays that C and Go share, so they
// are not available on wasm, where C has a memory of its own.

import (
	"unsafe"

	"gamemath/vector3"
	"goex/image/colorex"
)

// Mesh - Vertex data definning a mesh
type Mesh struct {
	// Number of vertices stored in arrays
	VertexCount int32
	// Number of triangles stored (indexed or not)
	TriangleCount int32
	// Vertex position (XYZ - 3 components per vertex) (shader-location = 0)
	Vertices *float32
	// Vertex texture coordinates (UV - 2 components per vertex) (shader-location = 1)
	Texcoords *float32
	// Vertex second texture coordinates (useful for lightmaps) (shader-location = 5)
	Texcoords2 *float32
	// Vertex normals (XYZ - 3 components per vertex) (shader-location = 2)
	Normals *float32
	// Vertex tangents (XYZ - 3 components per vertex) (shader-location = 4)
	Tangents *float32
	// Vertex colors (RGBA - 4 components per vertex) (shader-location = 3)
	Colors *uint8
	// Vertex indices (in case vertex data comes indexed)
	Indices *uint16
	// AnimVertices
	AnimVertices *float32
	// AnimNormals
	AnimNormals *float32
	// BoneIds
	BoneIds *int32
	// BoneWeights
	BoneWeights *float32
	// Bones animated transformation matrices
	BoneMatrices *Matrix
	// Number of bones
	BoneCount int32
	// OpenGL Vertex Array Object id
	VaoID uint32
	// OpenGL Vertex Buffer Objects id (7 types of vertex data)
	VboID *uint32
}

func (m Mesh) IsValid() bool {
	if m.Vertices != nil && unsafe.Slice(m.VboID, 1)[0] == 0 {
		return false
	} // Vertex position buffer not uploaded to GPU
	if m.Texcoords != nil && unsafe.Slice(m.VboID, 2)[1] == 0 {
		return false
	} // Vertex textcoords buffer not uploaded to GPU
	if m.Normals != nil && unsafe.Slice(m.VboID, 3)[2] == 0 {
		return false
	} // Vertex normals buffer not uploaded to GPU
	if m.Colors != nil && unsafe.Slice(m.VboID, 4)[3] == 0 {
		return false
	} // Vertex colors buffer not uploaded to GPU
	if m.Tangents != nil && unsafe.Slice(m.VboID, 5)[4] == 0 {
		return false
	} // Vertex tangents buffer not uploaded to GPU
	if m.Texcoords2 != nil && unsafe.Slice(m.VboID, 6)[5] == 0 {
		return false
	} // Vertex texcoords2 buffer not uploaded to GPU
	if m.Indices != nil && unsafe.Slice(m.VboID, 7)[6] == 0 {
		return false
	} // Vertex indices buffer not uploaded to GPU
	if m.BoneIds != nil && unsafe.Slice(m.VboID, 8)[7] == 0 {
		return false
	} // Vertex boneIds buffer not uploaded to GPU
	if m.BoneWeights != nil && unsafe.Slice(m.VboID, 9)[8] == 0 {
		return false
	} // Vertex boneWeights buffer not uploaded to GPU

	// NOTE: Some OpenGL versions do not support VAO, so we don't check it
	//if m.VaoId == 0 { return false; break }

	return true
}

func (m *Mesh) Unload() {
	*m = UnloadMesh(*m)
}

// Material type
type Material struct {
	// Shader
	Shader Shader
	// Maps
	Maps *MaterialMap
	// Generic parameters (if required)
	Params [4]float32
}

// IsMaterialValid - Check if a material is valid (shader assigned, map textures loaded in GPU)
func (m Material) IsValid() bool {
	result := false

	if m.Maps != nil && // Validate material contain some map
		m.Shader.IsValid() { // Validate material shader is valid
		result = true
	}

	// TODO: Check if available maps contain loaded textures

	return result
}

func (m *Material) Unload() {
	*m = UnloadMaterial(*m)
}

// GetMap - Get pointer to MaterialMap by map type
func (m Material) GetMap(index int32) *MaterialMap {
	return (*MaterialMap)(unsafe.Pointer(uintptr(unsafe.Pointer(m.Maps)) + uintptr(index)*unsafe.Sizeof(MaterialMap{})))
}

// MaterialMap type
type MaterialMap struct {
	// Texture
	Texture Texture2D
	// Color
	Color colorex.RGBA
	// Value
	Value float32
}

// Model is struct of model, meshes, materials and animation data
type Model struct {
	// Local transform matrix
	Transform Matrix
	// Number of meshes
	MeshCount int32
	// Number of materials
	MaterialCount int32
	// Meshes array (c array)
	//
	// Use Model.GetMeshes instead (go slice)
	Meshes *Mesh
	// Materials array (c array)
	//
	// Use Model.GetMaterials instead (go slice)
	Materials *Material
	// Mesh material number
	MeshMaterial *int32
	// Number of bones
	BoneCount int32
	// Bones information (skeleton) (c array)
	//
	// Use Model.GetBones instead (go slice)
	Bones *BoneInfo
	// Bones base transformation (pose) (c array)
	//
	// Use Model.GetBindPose instead (go slice)
	BindPose *Transform
}

func (model Model) IsValid() bool {
	result := false

	if (model.Meshes != nil) && // Validate model contains some mesh
		(model.Materials != nil) && // Validate model contains some material (at least default one)
		(model.MeshMaterial != nil) && // Validate mesh-material linkage
		(model.MeshCount > 0) && // Validate mesh count
		(model.MaterialCount > 0) { // Validate material count
		result = true
	}

	// NOTE: Many elements could be validated from a model, including every model mesh VAO/VBOs
	// but some VBOs could not be used, it depends on Mesh vertex data
	for _, mesh := range model.GetMeshes() {
		if !mesh.IsValid() {
			return false
		}
	}

	return result
}

func (m *Model) Unload() {
	*m = UnloadModel(*m)
}

// GetMeshes returns the meshes of a model as go slice
func (m Model) GetMeshes() []Mesh {
	return unsafe.Slice(m.Meshes, m.MeshCount)
}

// GetMaterials returns the materials of a model as go slice
func (m Model) GetMaterials() []Material {
	return unsafe.Slice(m.Materials, m.MaterialCount)
}

// GetBones returns the bones information (skeleton) of a model as go slice
func (m Model) GetBones() []BoneInfo {
	return unsafe.Slice(m.Bones, m.BoneCount)
}

// GetBindPose returns the bones base transformation of a model as go slice
func (m Model) GetBindPose() []Transform {
	return unsafe.Slice(m.BindPose, m.BoneCount)
}

// BoneInfo type
type BoneInfo struct {
	Name   [32]int8
	Parent int32
}

// Transform type
type Transform struct {
	Translation vector3.Float32
	Rotation    Quaternion
	Scale       vector3.Float32
}

// ModelAnimation type
type ModelAnimation struct {
	BoneCount  int32
	FrameCount int32
	Bones      *BoneInfo
	FramePoses **Transform
	Name       [32]uint8
}

// GetBones returns the bones information (skeleton) of a ModelAnimation as go slice
func (m ModelAnimation) GetBones() []BoneInfo {
	return unsafe.Slice(m.Bones, m.BoneCount)
}

// GetFramePose returns the Transform for a specific bone at a specific frame
func (m ModelAnimation) GetFramePose(frame, bone int) Transform {
	framePoses := unsafe.Slice(m.FramePoses, m.FrameCount)
	return unsafe.Slice(framePoses[frame], m.BoneCount)[bone]
}

// GetName returns the ModelAnimation's name as go string
func (m ModelAnimation) GetName() string {
	var end int
	for end = range m.Name {
		if m.Name[end] == 0 {
			break
		}
	}
	return string(m.Name[:end])
}
