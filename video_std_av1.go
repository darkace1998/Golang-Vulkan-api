package vulkan

// AV1 types of the Vulkan video std headers (vk_video/vulkan_video_codec_av1std*.h).
//
// The structs have the same memory layout as their C counterparts, which
// video_std_layout.go checks at compile time, so they are passed to the driver
// without conversion. Fields keep the names of the C fields, which in turn follow
// the syntax elements of the codec specification.
//
// Pointer fields refer either to a single struct or, where the specification
// has a list, to the first element of an array: use &slice[0]. The pointed-to
// memory only has to stay unchanged until the function it is passed to returns.

// Array sizes and special values of vulkan_video_codec_av1std.h.
const (
	StdVideoAV1NumRefFrames             = 8
	StdVideoAV1RefsPerFrame             = 7
	StdVideoAV1TotalRefsPerFrame        = 8
	StdVideoAV1MaxTileCols              = 64
	StdVideoAV1MaxTileRows              = 64
	StdVideoAV1MaxSegments              = 8
	StdVideoAV1SegLvlMax                = 8
	StdVideoAV1PrimaryRefNone           = 7
	StdVideoAV1SelectIntegerMv          = 2
	StdVideoAV1SelectScreenContentTools = 2
	StdVideoAV1SkipModeFrames           = 2
	StdVideoAV1MaxLoopFilterStrengths   = 4
	StdVideoAV1LoopFilterAdjustments    = 2
	StdVideoAV1MaxCdefFilterStrengths   = 8
	StdVideoAV1MaxNumPlanes             = 3
	StdVideoAV1GlobalMotionParams       = 6
	StdVideoAV1MaxNumYPoints            = 14
	StdVideoAV1MaxNumCbPoints           = 10
	StdVideoAV1MaxNumCrPoints           = 10
	StdVideoAV1MaxNumPosLuma            = 24
	StdVideoAV1MaxNumPosChroma          = 25
)

// StdVideoAV1Profile mirrors the C enum of the same name.
type StdVideoAV1Profile int32

const (
	StdVideoAV1ProfileMain         StdVideoAV1Profile = 0
	StdVideoAV1ProfileHigh         StdVideoAV1Profile = 1
	StdVideoAV1ProfileProfessional StdVideoAV1Profile = 2
	StdVideoAV1ProfileInvalid      StdVideoAV1Profile = 0x7FFFFFFF
)

// StdVideoAV1Level mirrors the C enum of the same name.
type StdVideoAV1Level int32

const (
	StdVideoAV1Level2_0     StdVideoAV1Level = 0
	StdVideoAV1Level2_1     StdVideoAV1Level = 1
	StdVideoAV1Level2_2     StdVideoAV1Level = 2
	StdVideoAV1Level2_3     StdVideoAV1Level = 3
	StdVideoAV1Level3_0     StdVideoAV1Level = 4
	StdVideoAV1Level3_1     StdVideoAV1Level = 5
	StdVideoAV1Level3_2     StdVideoAV1Level = 6
	StdVideoAV1Level3_3     StdVideoAV1Level = 7
	StdVideoAV1Level4_0     StdVideoAV1Level = 8
	StdVideoAV1Level4_1     StdVideoAV1Level = 9
	StdVideoAV1Level4_2     StdVideoAV1Level = 10
	StdVideoAV1Level4_3     StdVideoAV1Level = 11
	StdVideoAV1Level5_0     StdVideoAV1Level = 12
	StdVideoAV1Level5_1     StdVideoAV1Level = 13
	StdVideoAV1Level5_2     StdVideoAV1Level = 14
	StdVideoAV1Level5_3     StdVideoAV1Level = 15
	StdVideoAV1Level6_0     StdVideoAV1Level = 16
	StdVideoAV1Level6_1     StdVideoAV1Level = 17
	StdVideoAV1Level6_2     StdVideoAV1Level = 18
	StdVideoAV1Level6_3     StdVideoAV1Level = 19
	StdVideoAV1Level7_0     StdVideoAV1Level = 20
	StdVideoAV1Level7_1     StdVideoAV1Level = 21
	StdVideoAV1Level7_2     StdVideoAV1Level = 22
	StdVideoAV1Level7_3     StdVideoAV1Level = 23
	StdVideoAV1LevelInvalid StdVideoAV1Level = 0x7FFFFFFF
)

// StdVideoAV1FrameType mirrors the C enum of the same name.
type StdVideoAV1FrameType int32

const (
	StdVideoAV1FrameTypeKey       StdVideoAV1FrameType = 0
	StdVideoAV1FrameTypeInter     StdVideoAV1FrameType = 1
	StdVideoAV1FrameTypeIntraOnly StdVideoAV1FrameType = 2
	StdVideoAV1FrameTypeSwitch    StdVideoAV1FrameType = 3
	StdVideoAV1FrameTypeInvalid   StdVideoAV1FrameType = 0x7FFFFFFF
)

// StdVideoAV1ReferenceName mirrors the C enum of the same name.
type StdVideoAV1ReferenceName int32

const (
	StdVideoAV1ReferenceNameIntraFrame   StdVideoAV1ReferenceName = 0
	StdVideoAV1ReferenceNameLastFrame    StdVideoAV1ReferenceName = 1
	StdVideoAV1ReferenceNameLast2Frame   StdVideoAV1ReferenceName = 2
	StdVideoAV1ReferenceNameLast3Frame   StdVideoAV1ReferenceName = 3
	StdVideoAV1ReferenceNameGoldenFrame  StdVideoAV1ReferenceName = 4
	StdVideoAV1ReferenceNameBwdrefFrame  StdVideoAV1ReferenceName = 5
	StdVideoAV1ReferenceNameAltref2Frame StdVideoAV1ReferenceName = 6
	StdVideoAV1ReferenceNameAltrefFrame  StdVideoAV1ReferenceName = 7
	StdVideoAV1ReferenceNameInvalid      StdVideoAV1ReferenceName = 0x7FFFFFFF
)

// StdVideoAV1InterpolationFilter mirrors the C enum of the same name.
type StdVideoAV1InterpolationFilter int32

const (
	StdVideoAV1InterpolationFilterEighttap       StdVideoAV1InterpolationFilter = 0
	StdVideoAV1InterpolationFilterEighttapSmooth StdVideoAV1InterpolationFilter = 1
	StdVideoAV1InterpolationFilterEighttapSharp  StdVideoAV1InterpolationFilter = 2
	StdVideoAV1InterpolationFilterBilinear       StdVideoAV1InterpolationFilter = 3
	StdVideoAV1InterpolationFilterSwitchable     StdVideoAV1InterpolationFilter = 4
	StdVideoAV1InterpolationFilterInvalid        StdVideoAV1InterpolationFilter = 0x7FFFFFFF
)

// StdVideoAV1TxMode mirrors the C enum of the same name.
type StdVideoAV1TxMode int32

const (
	StdVideoAV1TxModeOnly4x4 StdVideoAV1TxMode = 0
	StdVideoAV1TxModeLargest StdVideoAV1TxMode = 1
	StdVideoAV1TxModeSelect  StdVideoAV1TxMode = 2
	StdVideoAV1TxModeInvalid StdVideoAV1TxMode = 0x7FFFFFFF
)

// StdVideoAV1FrameRestorationType mirrors the C enum of the same name.
type StdVideoAV1FrameRestorationType int32

const (
	StdVideoAV1FrameRestorationTypeNone       StdVideoAV1FrameRestorationType = 0
	StdVideoAV1FrameRestorationTypeWiener     StdVideoAV1FrameRestorationType = 1
	StdVideoAV1FrameRestorationTypeSgrproj    StdVideoAV1FrameRestorationType = 2
	StdVideoAV1FrameRestorationTypeSwitchable StdVideoAV1FrameRestorationType = 3
	StdVideoAV1FrameRestorationTypeInvalid    StdVideoAV1FrameRestorationType = 0x7FFFFFFF
)

// StdVideoAV1ColorPrimaries mirrors the C enum of the same name.
type StdVideoAV1ColorPrimaries int32

const (
	StdVideoAV1ColorPrimariesBt709         StdVideoAV1ColorPrimaries = 1
	StdVideoAV1ColorPrimariesUnspecified   StdVideoAV1ColorPrimaries = 2
	StdVideoAV1ColorPrimariesBt470M        StdVideoAV1ColorPrimaries = 4
	StdVideoAV1ColorPrimariesBt470BG       StdVideoAV1ColorPrimaries = 5
	StdVideoAV1ColorPrimariesBt601         StdVideoAV1ColorPrimaries = 6
	StdVideoAV1ColorPrimariesSmpte240      StdVideoAV1ColorPrimaries = 7
	StdVideoAV1ColorPrimariesGenericFilm   StdVideoAV1ColorPrimaries = 8
	StdVideoAV1ColorPrimariesBt2020        StdVideoAV1ColorPrimaries = 9
	StdVideoAV1ColorPrimariesXyz           StdVideoAV1ColorPrimaries = 10
	StdVideoAV1ColorPrimariesSmpte431      StdVideoAV1ColorPrimaries = 11
	StdVideoAV1ColorPrimariesSmpte432      StdVideoAV1ColorPrimaries = 12
	StdVideoAV1ColorPrimariesEbu3213       StdVideoAV1ColorPrimaries = 22
	StdVideoAV1ColorPrimariesInvalid       StdVideoAV1ColorPrimaries = 0x7FFFFFFF
	StdVideoAV1ColorPrimariesBtUnspecified StdVideoAV1ColorPrimaries = StdVideoAV1ColorPrimariesUnspecified
)

// StdVideoAV1TransferCharacteristics mirrors the C enum of the same name.
type StdVideoAV1TransferCharacteristics int32

const (
	StdVideoAV1TransferCharacteristicsReserved0    StdVideoAV1TransferCharacteristics = 0
	StdVideoAV1TransferCharacteristicsBt709        StdVideoAV1TransferCharacteristics = 1
	StdVideoAV1TransferCharacteristicsUnspecified  StdVideoAV1TransferCharacteristics = 2
	StdVideoAV1TransferCharacteristicsReserved3    StdVideoAV1TransferCharacteristics = 3
	StdVideoAV1TransferCharacteristicsBt470M       StdVideoAV1TransferCharacteristics = 4
	StdVideoAV1TransferCharacteristicsBt470BG      StdVideoAV1TransferCharacteristics = 5
	StdVideoAV1TransferCharacteristicsBt601        StdVideoAV1TransferCharacteristics = 6
	StdVideoAV1TransferCharacteristicsSmpte240     StdVideoAV1TransferCharacteristics = 7
	StdVideoAV1TransferCharacteristicsLinear       StdVideoAV1TransferCharacteristics = 8
	StdVideoAV1TransferCharacteristicsLog100       StdVideoAV1TransferCharacteristics = 9
	StdVideoAV1TransferCharacteristicsLog100Sqrt10 StdVideoAV1TransferCharacteristics = 10
	StdVideoAV1TransferCharacteristicsIec61966     StdVideoAV1TransferCharacteristics = 11
	StdVideoAV1TransferCharacteristicsBt1361       StdVideoAV1TransferCharacteristics = 12
	StdVideoAV1TransferCharacteristicsSrgb         StdVideoAV1TransferCharacteristics = 13
	StdVideoAV1TransferCharacteristicsBt2020_10Bit StdVideoAV1TransferCharacteristics = 14
	StdVideoAV1TransferCharacteristicsBt2020_12Bit StdVideoAV1TransferCharacteristics = 15
	StdVideoAV1TransferCharacteristicsSmpte2084    StdVideoAV1TransferCharacteristics = 16
	StdVideoAV1TransferCharacteristicsSmpte428     StdVideoAV1TransferCharacteristics = 17
	StdVideoAV1TransferCharacteristicsHlg          StdVideoAV1TransferCharacteristics = 18
	StdVideoAV1TransferCharacteristicsInvalid      StdVideoAV1TransferCharacteristics = 0x7FFFFFFF
)

// StdVideoAV1MatrixCoefficients mirrors the C enum of the same name.
type StdVideoAV1MatrixCoefficients int32

const (
	StdVideoAV1MatrixCoefficientsIdentity    StdVideoAV1MatrixCoefficients = 0
	StdVideoAV1MatrixCoefficientsBt709       StdVideoAV1MatrixCoefficients = 1
	StdVideoAV1MatrixCoefficientsUnspecified StdVideoAV1MatrixCoefficients = 2
	StdVideoAV1MatrixCoefficientsReserved3   StdVideoAV1MatrixCoefficients = 3
	StdVideoAV1MatrixCoefficientsFcc         StdVideoAV1MatrixCoefficients = 4
	StdVideoAV1MatrixCoefficientsBt470BG     StdVideoAV1MatrixCoefficients = 5
	StdVideoAV1MatrixCoefficientsBt601       StdVideoAV1MatrixCoefficients = 6
	StdVideoAV1MatrixCoefficientsSmpte240    StdVideoAV1MatrixCoefficients = 7
	StdVideoAV1MatrixCoefficientsSmpteYcgco  StdVideoAV1MatrixCoefficients = 8
	StdVideoAV1MatrixCoefficientsBt2020Ncl   StdVideoAV1MatrixCoefficients = 9
	StdVideoAV1MatrixCoefficientsBt2020Cl    StdVideoAV1MatrixCoefficients = 10
	StdVideoAV1MatrixCoefficientsSmpte2085   StdVideoAV1MatrixCoefficients = 11
	StdVideoAV1MatrixCoefficientsChromatNcl  StdVideoAV1MatrixCoefficients = 12
	StdVideoAV1MatrixCoefficientsChromatCl   StdVideoAV1MatrixCoefficients = 13
	StdVideoAV1MatrixCoefficientsIctcp       StdVideoAV1MatrixCoefficients = 14
	StdVideoAV1MatrixCoefficientsInvalid     StdVideoAV1MatrixCoefficients = 0x7FFFFFFF
)

// StdVideoAV1ChromaSamplePosition mirrors the C enum of the same name.
type StdVideoAV1ChromaSamplePosition int32

const (
	StdVideoAV1ChromaSamplePositionUnknown   StdVideoAV1ChromaSamplePosition = 0
	StdVideoAV1ChromaSamplePositionVertical  StdVideoAV1ChromaSamplePosition = 1
	StdVideoAV1ChromaSamplePositionColocated StdVideoAV1ChromaSamplePosition = 2
	StdVideoAV1ChromaSamplePositionReserved  StdVideoAV1ChromaSamplePosition = 3
	StdVideoAV1ChromaSamplePositionInvalid   StdVideoAV1ChromaSamplePosition = 0x7FFFFFFF
)

// StdVideoAV1ColorConfigFlags holds the bit field of the C struct of the same name.
type StdVideoAV1ColorConfigFlags uint32

const (
	StdVideoAV1ColorConfigMonoChromeFlag              StdVideoAV1ColorConfigFlags = 1 << 0
	StdVideoAV1ColorConfigColorRangeFlag              StdVideoAV1ColorConfigFlags = 1 << 1
	StdVideoAV1ColorConfigSeparateUvDeltaQFlag        StdVideoAV1ColorConfigFlags = 1 << 2
	StdVideoAV1ColorConfigColorDescriptionPresentFlag StdVideoAV1ColorConfigFlags = 1 << 3
)

// StdVideoAV1ColorConfig mirrors the C struct of the same name.
type StdVideoAV1ColorConfig struct {
	Flags                   StdVideoAV1ColorConfigFlags
	BitDepth                uint8
	SubsamplingX            uint8
	SubsamplingY            uint8
	Reserved1               uint8
	ColorPrimaries          StdVideoAV1ColorPrimaries
	TransferCharacteristics StdVideoAV1TransferCharacteristics
	MatrixCoefficients      StdVideoAV1MatrixCoefficients
	ChromaSamplePosition    StdVideoAV1ChromaSamplePosition
}

// StdVideoAV1TimingInfoFlags holds the bit field of the C struct of the same name.
type StdVideoAV1TimingInfoFlags uint32

const (
	StdVideoAV1TimingInfoEqualPictureIntervalFlag StdVideoAV1TimingInfoFlags = 1 << 0
)

// StdVideoAV1TimingInfo mirrors the C struct of the same name.
type StdVideoAV1TimingInfo struct {
	Flags                    StdVideoAV1TimingInfoFlags
	NumUnitsInDisplayTick    uint32
	TimeScale                uint32
	NumTicksPerPictureMinus1 uint32
}

// StdVideoAV1LoopFilterFlags holds the bit field of the C struct of the same name.
type StdVideoAV1LoopFilterFlags uint32

const (
	StdVideoAV1LoopFilterLoopFilterDeltaEnabledFlag StdVideoAV1LoopFilterFlags = 1 << 0
	StdVideoAV1LoopFilterLoopFilterDeltaUpdateFlag  StdVideoAV1LoopFilterFlags = 1 << 1
)

// StdVideoAV1LoopFilter mirrors the C struct of the same name.
type StdVideoAV1LoopFilter struct {
	Flags                StdVideoAV1LoopFilterFlags
	LoopFilterLevel      [StdVideoAV1MaxLoopFilterStrengths]uint8
	LoopFilterSharpness  uint8
	UpdateRefDelta       uint8
	LoopFilterRefDeltas  [StdVideoAV1TotalRefsPerFrame]int8
	UpdateModeDelta      uint8
	LoopFilterModeDeltas [StdVideoAV1LoopFilterAdjustments]int8
}

// StdVideoAV1QuantizationFlags holds the bit field of the C struct of the same name.
type StdVideoAV1QuantizationFlags uint32

const (
	StdVideoAV1QuantizationUsingQmatrixFlag StdVideoAV1QuantizationFlags = 1 << 0
	StdVideoAV1QuantizationDiffUvDeltaFlag  StdVideoAV1QuantizationFlags = 1 << 1
)

// StdVideoAV1Quantization mirrors the C struct of the same name.
type StdVideoAV1Quantization struct {
	Flags     StdVideoAV1QuantizationFlags
	BaseQIdx  uint8
	DeltaQYDc int8
	DeltaQUDc int8
	DeltaQUAc int8
	DeltaQVDc int8
	DeltaQVAc int8
	QmY       uint8
	QmU       uint8
	QmV       uint8
}

// StdVideoAV1Segmentation mirrors the C struct of the same name.
type StdVideoAV1Segmentation struct {
	FeatureEnabled [StdVideoAV1MaxSegments]uint8
	FeatureData    [StdVideoAV1MaxSegments][StdVideoAV1SegLvlMax]int16
}

// StdVideoAV1TileInfoFlags holds the bit field of the C struct of the same name.
type StdVideoAV1TileInfoFlags uint32

const (
	StdVideoAV1TileInfoUniformTileSpacingFlag StdVideoAV1TileInfoFlags = 1 << 0
)

// StdVideoAV1TileInfo mirrors the C struct of the same name.
type StdVideoAV1TileInfo struct {
	Flags               StdVideoAV1TileInfoFlags
	TileCols            uint8
	TileRows            uint8
	ContextUpdateTileId uint16
	TileSizeBytesMinus1 uint8
	Reserved1           [7]uint8
	MiColStarts         *uint16
	MiRowStarts         *uint16
	WidthInSbsMinus1    *uint16
	HeightInSbsMinus1   *uint16
}

// StdVideoAV1CDEF mirrors the C struct of the same name.
type StdVideoAV1CDEF struct {
	CdefDampingMinus3 uint8
	CdefBits          uint8
	CdefYPriStrength  [StdVideoAV1MaxCdefFilterStrengths]uint8
	CdefYSecStrength  [StdVideoAV1MaxCdefFilterStrengths]uint8
	CdefUvPriStrength [StdVideoAV1MaxCdefFilterStrengths]uint8
	CdefUvSecStrength [StdVideoAV1MaxCdefFilterStrengths]uint8
}

// StdVideoAV1LoopRestoration mirrors the C struct of the same name.
type StdVideoAV1LoopRestoration struct {
	FrameRestorationType [StdVideoAV1MaxNumPlanes]StdVideoAV1FrameRestorationType
	LoopRestorationSize  [StdVideoAV1MaxNumPlanes]uint16
}

// StdVideoAV1GlobalMotion mirrors the C struct of the same name.
type StdVideoAV1GlobalMotion struct {
	GmType   [StdVideoAV1NumRefFrames]uint8
	GmParams [StdVideoAV1NumRefFrames][StdVideoAV1GlobalMotionParams]int32
}

// StdVideoAV1FilmGrainFlags holds the bit field of the C struct of the same name.
type StdVideoAV1FilmGrainFlags uint32

const (
	StdVideoAV1FilmGrainChromaScalingFromLumaFlag StdVideoAV1FilmGrainFlags = 1 << 0
	StdVideoAV1FilmGrainOverlapFlag               StdVideoAV1FilmGrainFlags = 1 << 1
	StdVideoAV1FilmGrainClipToRestrictedRangeFlag StdVideoAV1FilmGrainFlags = 1 << 2
	StdVideoAV1FilmGrainUpdateGrainFlag           StdVideoAV1FilmGrainFlags = 1 << 3
)

// StdVideoAV1FilmGrain mirrors the C struct of the same name.
type StdVideoAV1FilmGrain struct {
	Flags                 StdVideoAV1FilmGrainFlags
	GrainScalingMinus8    uint8
	ArCoeffLag            uint8
	ArCoeffShiftMinus6    uint8
	GrainScaleShift       uint8
	GrainSeed             uint16
	FilmGrainParamsRefIdx uint8
	NumYPoints            uint8
	PointYValue           [StdVideoAV1MaxNumYPoints]uint8
	PointYScaling         [StdVideoAV1MaxNumYPoints]uint8
	NumCbPoints           uint8
	PointCbValue          [StdVideoAV1MaxNumCbPoints]uint8
	PointCbScaling        [StdVideoAV1MaxNumCbPoints]uint8
	NumCrPoints           uint8
	PointCrValue          [StdVideoAV1MaxNumCrPoints]uint8
	PointCrScaling        [StdVideoAV1MaxNumCrPoints]uint8
	ArCoeffsYPlus128      [StdVideoAV1MaxNumPosLuma]int8
	ArCoeffsCbPlus128     [StdVideoAV1MaxNumPosChroma]int8
	ArCoeffsCrPlus128     [StdVideoAV1MaxNumPosChroma]int8
	CbMult                uint8
	CbLumaMult            uint8
	CbOffset              uint16
	CrMult                uint8
	CrLumaMult            uint8
	CrOffset              uint16
}

// StdVideoAV1SequenceHeaderFlags holds the bit field of the C struct of the same name.
type StdVideoAV1SequenceHeaderFlags uint32

const (
	StdVideoAV1SequenceHeaderStillPictureFlag               StdVideoAV1SequenceHeaderFlags = 1 << 0
	StdVideoAV1SequenceHeaderReducedStillPictureHeaderFlag  StdVideoAV1SequenceHeaderFlags = 1 << 1
	StdVideoAV1SequenceHeaderUse128x128SuperblockFlag       StdVideoAV1SequenceHeaderFlags = 1 << 2
	StdVideoAV1SequenceHeaderEnableFilterIntraFlag          StdVideoAV1SequenceHeaderFlags = 1 << 3
	StdVideoAV1SequenceHeaderEnableIntraEdgeFilterFlag      StdVideoAV1SequenceHeaderFlags = 1 << 4
	StdVideoAV1SequenceHeaderEnableInterintraCompoundFlag   StdVideoAV1SequenceHeaderFlags = 1 << 5
	StdVideoAV1SequenceHeaderEnableMaskedCompoundFlag       StdVideoAV1SequenceHeaderFlags = 1 << 6
	StdVideoAV1SequenceHeaderEnableWarpedMotionFlag         StdVideoAV1SequenceHeaderFlags = 1 << 7
	StdVideoAV1SequenceHeaderEnableDualFilterFlag           StdVideoAV1SequenceHeaderFlags = 1 << 8
	StdVideoAV1SequenceHeaderEnableOrderHintFlag            StdVideoAV1SequenceHeaderFlags = 1 << 9
	StdVideoAV1SequenceHeaderEnableJntCompFlag              StdVideoAV1SequenceHeaderFlags = 1 << 10
	StdVideoAV1SequenceHeaderEnableRefFrameMvsFlag          StdVideoAV1SequenceHeaderFlags = 1 << 11
	StdVideoAV1SequenceHeaderFrameIdNumbersPresentFlag      StdVideoAV1SequenceHeaderFlags = 1 << 12
	StdVideoAV1SequenceHeaderEnableSuperresFlag             StdVideoAV1SequenceHeaderFlags = 1 << 13
	StdVideoAV1SequenceHeaderEnableCdefFlag                 StdVideoAV1SequenceHeaderFlags = 1 << 14
	StdVideoAV1SequenceHeaderEnableRestorationFlag          StdVideoAV1SequenceHeaderFlags = 1 << 15
	StdVideoAV1SequenceHeaderFilmGrainParamsPresentFlag     StdVideoAV1SequenceHeaderFlags = 1 << 16
	StdVideoAV1SequenceHeaderTimingInfoPresentFlag          StdVideoAV1SequenceHeaderFlags = 1 << 17
	StdVideoAV1SequenceHeaderInitialDisplayDelayPresentFlag StdVideoAV1SequenceHeaderFlags = 1 << 18
)

// StdVideoAV1SequenceHeader mirrors the C struct of the same name.
type StdVideoAV1SequenceHeader struct {
	Flags                         StdVideoAV1SequenceHeaderFlags
	SeqProfile                    StdVideoAV1Profile
	FrameWidthBitsMinus1          uint8
	FrameHeightBitsMinus1         uint8
	MaxFrameWidthMinus1           uint16
	MaxFrameHeightMinus1          uint16
	DeltaFrameIdLengthMinus2      uint8
	AdditionalFrameIdLengthMinus1 uint8
	OrderHintBitsMinus1           uint8
	SeqForceIntegerMv             uint8
	SeqForceScreenContentTools    uint8
	Reserved1                     [5]uint8
	ColorConfig                   *StdVideoAV1ColorConfig
	TimingInfo                    *StdVideoAV1TimingInfo
}

// StdVideoDecodeAV1PictureInfoFlags holds the bit field of the C struct of the same name.
type StdVideoDecodeAV1PictureInfoFlags uint32

const (
	StdVideoDecodeAV1PictureInfoErrorResilientModeFlag          StdVideoDecodeAV1PictureInfoFlags = 1 << 0
	StdVideoDecodeAV1PictureInfoDisableCdfUpdateFlag            StdVideoDecodeAV1PictureInfoFlags = 1 << 1
	StdVideoDecodeAV1PictureInfoUseSuperresFlag                 StdVideoDecodeAV1PictureInfoFlags = 1 << 2
	StdVideoDecodeAV1PictureInfoRenderAndFrameSizeDifferentFlag StdVideoDecodeAV1PictureInfoFlags = 1 << 3
	StdVideoDecodeAV1PictureInfoAllowScreenContentToolsFlag     StdVideoDecodeAV1PictureInfoFlags = 1 << 4
	StdVideoDecodeAV1PictureInfoIsFilterSwitchableFlag          StdVideoDecodeAV1PictureInfoFlags = 1 << 5
	StdVideoDecodeAV1PictureInfoForceIntegerMvFlag              StdVideoDecodeAV1PictureInfoFlags = 1 << 6
	StdVideoDecodeAV1PictureInfoFrameSizeOverrideFlag           StdVideoDecodeAV1PictureInfoFlags = 1 << 7
	StdVideoDecodeAV1PictureInfoBufferRemovalTimePresentFlag    StdVideoDecodeAV1PictureInfoFlags = 1 << 8
	StdVideoDecodeAV1PictureInfoAllowIntrabcFlag                StdVideoDecodeAV1PictureInfoFlags = 1 << 9
	StdVideoDecodeAV1PictureInfoFrameRefsShortSignalingFlag     StdVideoDecodeAV1PictureInfoFlags = 1 << 10
	StdVideoDecodeAV1PictureInfoAllowHighPrecisionMvFlag        StdVideoDecodeAV1PictureInfoFlags = 1 << 11
	StdVideoDecodeAV1PictureInfoIsMotionModeSwitchableFlag      StdVideoDecodeAV1PictureInfoFlags = 1 << 12
	StdVideoDecodeAV1PictureInfoUseRefFrameMvsFlag              StdVideoDecodeAV1PictureInfoFlags = 1 << 13
	StdVideoDecodeAV1PictureInfoDisableFrameEndUpdateCdfFlag    StdVideoDecodeAV1PictureInfoFlags = 1 << 14
	StdVideoDecodeAV1PictureInfoAllowWarpedMotionFlag           StdVideoDecodeAV1PictureInfoFlags = 1 << 15
	StdVideoDecodeAV1PictureInfoReducedTxSetFlag                StdVideoDecodeAV1PictureInfoFlags = 1 << 16
	StdVideoDecodeAV1PictureInfoReferenceSelectFlag             StdVideoDecodeAV1PictureInfoFlags = 1 << 17
	StdVideoDecodeAV1PictureInfoSkipModePresentFlag             StdVideoDecodeAV1PictureInfoFlags = 1 << 18
	StdVideoDecodeAV1PictureInfoDeltaQPresentFlag               StdVideoDecodeAV1PictureInfoFlags = 1 << 19
	StdVideoDecodeAV1PictureInfoDeltaLfPresentFlag              StdVideoDecodeAV1PictureInfoFlags = 1 << 20
	StdVideoDecodeAV1PictureInfoDeltaLfMultiFlag                StdVideoDecodeAV1PictureInfoFlags = 1 << 21
	StdVideoDecodeAV1PictureInfoSegmentationEnabledFlag         StdVideoDecodeAV1PictureInfoFlags = 1 << 22
	StdVideoDecodeAV1PictureInfoSegmentationUpdateMapFlag       StdVideoDecodeAV1PictureInfoFlags = 1 << 23
	StdVideoDecodeAV1PictureInfoSegmentationTemporalUpdateFlag  StdVideoDecodeAV1PictureInfoFlags = 1 << 24
	StdVideoDecodeAV1PictureInfoSegmentationUpdateDataFlag      StdVideoDecodeAV1PictureInfoFlags = 1 << 25
	StdVideoDecodeAV1PictureInfoUsesLrFlag                      StdVideoDecodeAV1PictureInfoFlags = 1 << 26
	StdVideoDecodeAV1PictureInfoUsesChromaLrFlag                StdVideoDecodeAV1PictureInfoFlags = 1 << 27
	StdVideoDecodeAV1PictureInfoApplyGrainFlag                  StdVideoDecodeAV1PictureInfoFlags = 1 << 28
)

// StdVideoDecodeAV1PictureInfo mirrors the C struct of the same name.
type StdVideoDecodeAV1PictureInfo struct {
	Flags               StdVideoDecodeAV1PictureInfoFlags
	FrameType           StdVideoAV1FrameType
	CurrentFrameId      uint32
	OrderHint           uint8
	PrimaryRefFrame     uint8
	RefreshFrameFlags   uint8
	Reserved1           uint8
	InterpolationFilter StdVideoAV1InterpolationFilter
	TxMode              StdVideoAV1TxMode
	DeltaQRes           uint8
	DeltaLfRes          uint8
	SkipModeFrame       [StdVideoAV1SkipModeFrames]uint8
	CodedDenom          uint8
	Reserved2           [3]uint8
	OrderHints          [StdVideoAV1NumRefFrames]uint8
	ExpectedFrameId     [StdVideoAV1NumRefFrames]uint32
	TileInfo            *StdVideoAV1TileInfo
	Quantization        *StdVideoAV1Quantization
	Segmentation        *StdVideoAV1Segmentation
	LoopFilter          *StdVideoAV1LoopFilter
	CDEF                *StdVideoAV1CDEF
	LoopRestoration     *StdVideoAV1LoopRestoration
	GlobalMotion        *StdVideoAV1GlobalMotion
	FilmGrain           *StdVideoAV1FilmGrain
}

// StdVideoDecodeAV1ReferenceInfoFlags holds the bit field of the C struct of the same name.
type StdVideoDecodeAV1ReferenceInfoFlags uint32

const (
	StdVideoDecodeAV1ReferenceInfoDisableFrameEndUpdateCdfFlag StdVideoDecodeAV1ReferenceInfoFlags = 1 << 0
	StdVideoDecodeAV1ReferenceInfoSegmentationEnabledFlag      StdVideoDecodeAV1ReferenceInfoFlags = 1 << 1
)

// StdVideoDecodeAV1ReferenceInfo mirrors the C struct of the same name.
type StdVideoDecodeAV1ReferenceInfo struct {
	Flags            StdVideoDecodeAV1ReferenceInfoFlags
	FrameType        uint8
	RefFrameSignBias uint8
	OrderHint        uint8
	SavedOrderHints  [StdVideoAV1NumRefFrames]uint8
}

// StdVideoEncodeAV1DecoderModelInfo mirrors the C struct of the same name.
type StdVideoEncodeAV1DecoderModelInfo struct {
	BufferDelayLengthMinus1           uint8
	BufferRemovalTimeLengthMinus1     uint8
	FramePresentationTimeLengthMinus1 uint8
	Reserved1                         uint8
	NumUnitsInDecodingTick            uint32
}

// StdVideoEncodeAV1ExtensionHeader mirrors the C struct of the same name.
type StdVideoEncodeAV1ExtensionHeader struct {
	TemporalId uint8
	SpatialId  uint8
}

// StdVideoEncodeAV1OperatingPointInfoFlags holds the bit field of the C struct of the same name.
type StdVideoEncodeAV1OperatingPointInfoFlags uint32

const (
	StdVideoEncodeAV1OperatingPointInfoDecoderModelPresentForThisOpFlag        StdVideoEncodeAV1OperatingPointInfoFlags = 1 << 0
	StdVideoEncodeAV1OperatingPointInfoLowDelayModeFlag                        StdVideoEncodeAV1OperatingPointInfoFlags = 1 << 1
	StdVideoEncodeAV1OperatingPointInfoInitialDisplayDelayPresentForThisOpFlag StdVideoEncodeAV1OperatingPointInfoFlags = 1 << 2
)

// StdVideoEncodeAV1OperatingPointInfo mirrors the C struct of the same name.
type StdVideoEncodeAV1OperatingPointInfo struct {
	Flags                     StdVideoEncodeAV1OperatingPointInfoFlags
	OperatingPointIdc         uint16
	SeqLevelIdx               uint8
	SeqTier                   uint8
	DecoderBufferDelay        uint32
	EncoderBufferDelay        uint32
	InitialDisplayDelayMinus1 uint8
}

// StdVideoEncodeAV1PictureInfoFlags holds the bit field of the C struct of the same name.
type StdVideoEncodeAV1PictureInfoFlags uint32

const (
	StdVideoEncodeAV1PictureInfoErrorResilientModeFlag          StdVideoEncodeAV1PictureInfoFlags = 1 << 0
	StdVideoEncodeAV1PictureInfoDisableCdfUpdateFlag            StdVideoEncodeAV1PictureInfoFlags = 1 << 1
	StdVideoEncodeAV1PictureInfoUseSuperresFlag                 StdVideoEncodeAV1PictureInfoFlags = 1 << 2
	StdVideoEncodeAV1PictureInfoRenderAndFrameSizeDifferentFlag StdVideoEncodeAV1PictureInfoFlags = 1 << 3
	StdVideoEncodeAV1PictureInfoAllowScreenContentToolsFlag     StdVideoEncodeAV1PictureInfoFlags = 1 << 4
	StdVideoEncodeAV1PictureInfoIsFilterSwitchableFlag          StdVideoEncodeAV1PictureInfoFlags = 1 << 5
	StdVideoEncodeAV1PictureInfoForceIntegerMvFlag              StdVideoEncodeAV1PictureInfoFlags = 1 << 6
	StdVideoEncodeAV1PictureInfoFrameSizeOverrideFlag           StdVideoEncodeAV1PictureInfoFlags = 1 << 7
	StdVideoEncodeAV1PictureInfoBufferRemovalTimePresentFlag    StdVideoEncodeAV1PictureInfoFlags = 1 << 8
	StdVideoEncodeAV1PictureInfoAllowIntrabcFlag                StdVideoEncodeAV1PictureInfoFlags = 1 << 9
	StdVideoEncodeAV1PictureInfoFrameRefsShortSignalingFlag     StdVideoEncodeAV1PictureInfoFlags = 1 << 10
	StdVideoEncodeAV1PictureInfoAllowHighPrecisionMvFlag        StdVideoEncodeAV1PictureInfoFlags = 1 << 11
	StdVideoEncodeAV1PictureInfoIsMotionModeSwitchableFlag      StdVideoEncodeAV1PictureInfoFlags = 1 << 12
	StdVideoEncodeAV1PictureInfoUseRefFrameMvsFlag              StdVideoEncodeAV1PictureInfoFlags = 1 << 13
	StdVideoEncodeAV1PictureInfoDisableFrameEndUpdateCdfFlag    StdVideoEncodeAV1PictureInfoFlags = 1 << 14
	StdVideoEncodeAV1PictureInfoAllowWarpedMotionFlag           StdVideoEncodeAV1PictureInfoFlags = 1 << 15
	StdVideoEncodeAV1PictureInfoReducedTxSetFlag                StdVideoEncodeAV1PictureInfoFlags = 1 << 16
	StdVideoEncodeAV1PictureInfoSkipModePresentFlag             StdVideoEncodeAV1PictureInfoFlags = 1 << 17
	StdVideoEncodeAV1PictureInfoDeltaQPresentFlag               StdVideoEncodeAV1PictureInfoFlags = 1 << 18
	StdVideoEncodeAV1PictureInfoDeltaLfPresentFlag              StdVideoEncodeAV1PictureInfoFlags = 1 << 19
	StdVideoEncodeAV1PictureInfoDeltaLfMultiFlag                StdVideoEncodeAV1PictureInfoFlags = 1 << 20
	StdVideoEncodeAV1PictureInfoSegmentationEnabledFlag         StdVideoEncodeAV1PictureInfoFlags = 1 << 21
	StdVideoEncodeAV1PictureInfoSegmentationUpdateMapFlag       StdVideoEncodeAV1PictureInfoFlags = 1 << 22
	StdVideoEncodeAV1PictureInfoSegmentationTemporalUpdateFlag  StdVideoEncodeAV1PictureInfoFlags = 1 << 23
	StdVideoEncodeAV1PictureInfoSegmentationUpdateDataFlag      StdVideoEncodeAV1PictureInfoFlags = 1 << 24
	StdVideoEncodeAV1PictureInfoUsesLrFlag                      StdVideoEncodeAV1PictureInfoFlags = 1 << 25
	StdVideoEncodeAV1PictureInfoUsesChromaLrFlag                StdVideoEncodeAV1PictureInfoFlags = 1 << 26
	StdVideoEncodeAV1PictureInfoShowFrameFlag                   StdVideoEncodeAV1PictureInfoFlags = 1 << 27
	StdVideoEncodeAV1PictureInfoShowableFrameFlag               StdVideoEncodeAV1PictureInfoFlags = 1 << 28
)

// StdVideoEncodeAV1PictureInfo mirrors the C struct of the same name.
type StdVideoEncodeAV1PictureInfo struct {
	Flags                 StdVideoEncodeAV1PictureInfoFlags
	FrameType             StdVideoAV1FrameType
	FramePresentationTime uint32
	CurrentFrameId        uint32
	OrderHint             uint8
	PrimaryRefFrame       uint8
	RefreshFrameFlags     uint8
	CodedDenom            uint8
	RenderWidthMinus1     uint16
	RenderHeightMinus1    uint16
	InterpolationFilter   StdVideoAV1InterpolationFilter
	TxMode                StdVideoAV1TxMode
	DeltaQRes             uint8
	DeltaLfRes            uint8
	RefOrderHint          [StdVideoAV1NumRefFrames]uint8
	RefFrameIdx           [StdVideoAV1RefsPerFrame]int8
	Reserved1             [3]uint8
	DeltaFrameIdMinus1    [StdVideoAV1RefsPerFrame]uint32
	TileInfo              *StdVideoAV1TileInfo
	Quantization          *StdVideoAV1Quantization
	Segmentation          *StdVideoAV1Segmentation
	LoopFilter            *StdVideoAV1LoopFilter
	CDEF                  *StdVideoAV1CDEF
	LoopRestoration       *StdVideoAV1LoopRestoration
	GlobalMotion          *StdVideoAV1GlobalMotion
	ExtensionHeader       *StdVideoEncodeAV1ExtensionHeader
	BufferRemovalTimes    *uint32
}

// StdVideoEncodeAV1ReferenceInfoFlags holds the bit field of the C struct of the same name.
type StdVideoEncodeAV1ReferenceInfoFlags uint32

const (
	StdVideoEncodeAV1ReferenceInfoDisableFrameEndUpdateCdfFlag StdVideoEncodeAV1ReferenceInfoFlags = 1 << 0
	StdVideoEncodeAV1ReferenceInfoSegmentationEnabledFlag      StdVideoEncodeAV1ReferenceInfoFlags = 1 << 1
)

// StdVideoEncodeAV1ReferenceInfo mirrors the C struct of the same name.
type StdVideoEncodeAV1ReferenceInfo struct {
	Flags           StdVideoEncodeAV1ReferenceInfoFlags
	RefFrameId      uint32
	FrameType       StdVideoAV1FrameType
	OrderHint       uint8
	Reserved1       [3]uint8
	ExtensionHeader *StdVideoEncodeAV1ExtensionHeader
}
