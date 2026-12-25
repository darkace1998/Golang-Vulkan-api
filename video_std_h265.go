package vulkan

// H265 types of the Vulkan video std headers (vk_video/vulkan_video_codec_h265std*.h).
//
// The structs have the same memory layout as their C counterparts, which
// video_std_layout.go checks at compile time, so they are passed to the driver
// without conversion. Fields keep the names of the C fields, which in turn follow
// the syntax elements of the codec specification.
//
// Pointer fields refer either to a single struct or, where the specification
// has a list, to the first element of an array: use &slice[0]. The pointed-to
// memory only has to stay unchanged until the function it is passed to returns.

// Array sizes and special values of vulkan_video_codec_h265std.h.
const (
	StdVideoH265CpbCntListSize                      = 32
	StdVideoH265SublayersListSize                   = 7
	StdVideoH265ScalingList4x4NumLists              = 6
	StdVideoH265ScalingList4x4NumElements           = 16
	StdVideoH265ScalingList8x8NumLists              = 6
	StdVideoH265ScalingList8x8NumElements           = 64
	StdVideoH265ScalingList16x16NumLists            = 6
	StdVideoH265ScalingList16x16NumElements         = 64
	StdVideoH265ScalingList32x32NumLists            = 2
	StdVideoH265ScalingList32x32NumElements         = 64
	StdVideoH265ChromaQpOffsetListSize              = 6
	StdVideoH265ChromaQpOffsetTileColsListSize      = 19
	StdVideoH265ChromaQpOffsetTileRowsListSize      = 21
	StdVideoH265PredictorPaletteComponentsListSize  = 3
	StdVideoH265PredictorPaletteCompEntriesListSize = 128
	StdVideoH265MaxNumListRef                       = 15
	StdVideoH265MaxChromaPlanes                     = 2
	StdVideoH265MaxShortTermRefPicSets              = 64
	StdVideoH265MaxDpbSize                          = 16
	StdVideoH265MaxLongTermRefPicsSps               = 32
	StdVideoH265MaxLongTermPics                     = 16
	StdVideoH265MaxDeltaPoc                         = 48
	StdVideoH265NoReferencePicture                  = 0xFF
)

// StdVideoH265ChromaFormatIdc mirrors the C enum of the same name.
type StdVideoH265ChromaFormatIdc int32

const (
	StdVideoH265ChromaFormatIdcMonochrome StdVideoH265ChromaFormatIdc = 0
	StdVideoH265ChromaFormatIdc420        StdVideoH265ChromaFormatIdc = 1
	StdVideoH265ChromaFormatIdc422        StdVideoH265ChromaFormatIdc = 2
	StdVideoH265ChromaFormatIdc444        StdVideoH265ChromaFormatIdc = 3
	StdVideoH265ChromaFormatIdcInvalid    StdVideoH265ChromaFormatIdc = 0x7FFFFFFF
)

// StdVideoH265ProfileIdc mirrors the C enum of the same name.
type StdVideoH265ProfileIdc int32

const (
	StdVideoH265ProfileIdcMain                  StdVideoH265ProfileIdc = 1
	StdVideoH265ProfileIdcMain10                StdVideoH265ProfileIdc = 2
	StdVideoH265ProfileIdcMainStillPicture      StdVideoH265ProfileIdc = 3
	StdVideoH265ProfileIdcFormatRangeExtensions StdVideoH265ProfileIdc = 4
	StdVideoH265ProfileIdcSccExtensions         StdVideoH265ProfileIdc = 9
	StdVideoH265ProfileIdcInvalid               StdVideoH265ProfileIdc = 0x7FFFFFFF
)

// StdVideoH265LevelIdc mirrors the C enum of the same name.
type StdVideoH265LevelIdc int32

const (
	StdVideoH265LevelIdc1_0     StdVideoH265LevelIdc = 0
	StdVideoH265LevelIdc2_0     StdVideoH265LevelIdc = 1
	StdVideoH265LevelIdc2_1     StdVideoH265LevelIdc = 2
	StdVideoH265LevelIdc3_0     StdVideoH265LevelIdc = 3
	StdVideoH265LevelIdc3_1     StdVideoH265LevelIdc = 4
	StdVideoH265LevelIdc4_0     StdVideoH265LevelIdc = 5
	StdVideoH265LevelIdc4_1     StdVideoH265LevelIdc = 6
	StdVideoH265LevelIdc5_0     StdVideoH265LevelIdc = 7
	StdVideoH265LevelIdc5_1     StdVideoH265LevelIdc = 8
	StdVideoH265LevelIdc5_2     StdVideoH265LevelIdc = 9
	StdVideoH265LevelIdc6_0     StdVideoH265LevelIdc = 10
	StdVideoH265LevelIdc6_1     StdVideoH265LevelIdc = 11
	StdVideoH265LevelIdc6_2     StdVideoH265LevelIdc = 12
	StdVideoH265LevelIdcInvalid StdVideoH265LevelIdc = 0x7FFFFFFF
)

// StdVideoH265SliceType mirrors the C enum of the same name.
type StdVideoH265SliceType int32

const (
	StdVideoH265SliceTypeB       StdVideoH265SliceType = 0
	StdVideoH265SliceTypeP       StdVideoH265SliceType = 1
	StdVideoH265SliceTypeI       StdVideoH265SliceType = 2
	StdVideoH265SliceTypeInvalid StdVideoH265SliceType = 0x7FFFFFFF
)

// StdVideoH265PictureType mirrors the C enum of the same name.
type StdVideoH265PictureType int32

const (
	StdVideoH265PictureTypeP       StdVideoH265PictureType = 0
	StdVideoH265PictureTypeB       StdVideoH265PictureType = 1
	StdVideoH265PictureTypeI       StdVideoH265PictureType = 2
	StdVideoH265PictureTypeIdr     StdVideoH265PictureType = 3
	StdVideoH265PictureTypeInvalid StdVideoH265PictureType = 0x7FFFFFFF
)

// StdVideoH265AspectRatioIdc mirrors the C enum of the same name.
type StdVideoH265AspectRatioIdc int32

const (
	StdVideoH265AspectRatioIdcUnspecified StdVideoH265AspectRatioIdc = 0
	StdVideoH265AspectRatioIdcSquare      StdVideoH265AspectRatioIdc = 1
	StdVideoH265AspectRatioIdc12_11       StdVideoH265AspectRatioIdc = 2
	StdVideoH265AspectRatioIdc10_11       StdVideoH265AspectRatioIdc = 3
	StdVideoH265AspectRatioIdc16_11       StdVideoH265AspectRatioIdc = 4
	StdVideoH265AspectRatioIdc40_33       StdVideoH265AspectRatioIdc = 5
	StdVideoH265AspectRatioIdc24_11       StdVideoH265AspectRatioIdc = 6
	StdVideoH265AspectRatioIdc20_11       StdVideoH265AspectRatioIdc = 7
	StdVideoH265AspectRatioIdc32_11       StdVideoH265AspectRatioIdc = 8
	StdVideoH265AspectRatioIdc80_33       StdVideoH265AspectRatioIdc = 9
	StdVideoH265AspectRatioIdc18_11       StdVideoH265AspectRatioIdc = 10
	StdVideoH265AspectRatioIdc15_11       StdVideoH265AspectRatioIdc = 11
	StdVideoH265AspectRatioIdc64_33       StdVideoH265AspectRatioIdc = 12
	StdVideoH265AspectRatioIdc160_99      StdVideoH265AspectRatioIdc = 13
	StdVideoH265AspectRatioIdc4_3         StdVideoH265AspectRatioIdc = 14
	StdVideoH265AspectRatioIdc3_2         StdVideoH265AspectRatioIdc = 15
	StdVideoH265AspectRatioIdc2_1         StdVideoH265AspectRatioIdc = 16
	StdVideoH265AspectRatioIdcExtendedSar StdVideoH265AspectRatioIdc = 255
	StdVideoH265AspectRatioIdcInvalid     StdVideoH265AspectRatioIdc = 0x7FFFFFFF
)

// StdVideoH265DecPicBufMgr mirrors the C struct of the same name.
type StdVideoH265DecPicBufMgr struct {
	MaxLatencyIncreasePlus1  [StdVideoH265SublayersListSize]uint32
	MaxDecPicBufferingMinus1 [StdVideoH265SublayersListSize]uint8
	MaxNumReorderPics        [StdVideoH265SublayersListSize]uint8
}

// StdVideoH265SubLayerHrdParameters mirrors the C struct of the same name.
type StdVideoH265SubLayerHrdParameters struct {
	BitRateValueMinus1   [StdVideoH265CpbCntListSize]uint32
	CpbSizeValueMinus1   [StdVideoH265CpbCntListSize]uint32
	CpbSizeDuValueMinus1 [StdVideoH265CpbCntListSize]uint32
	BitRateDuValueMinus1 [StdVideoH265CpbCntListSize]uint32
	CbrFlag              uint32
}

// StdVideoH265HrdFlags holds the bit field of the C struct of the same name.
type StdVideoH265HrdFlags uint32

const (
	StdVideoH265HrdNalHrdParametersPresentFlag       StdVideoH265HrdFlags = 1 << 0
	StdVideoH265HrdVclHrdParametersPresentFlag       StdVideoH265HrdFlags = 1 << 1
	StdVideoH265HrdSubPicHrdParamsPresentFlag        StdVideoH265HrdFlags = 1 << 2
	StdVideoH265HrdSubPicCpbParamsInPicTimingSeiFlag StdVideoH265HrdFlags = 1 << 3
	// StdVideoH265HrdFixedPicRateGeneralFlagMask covers one bit per sub-layer, starting at StdVideoH265HrdFixedPicRateGeneralFlagShift.
	StdVideoH265HrdFixedPicRateGeneralFlagMask  StdVideoH265HrdFlags = 0xff << 4
	StdVideoH265HrdFixedPicRateGeneralFlagShift                      = 4
	// StdVideoH265HrdFixedPicRateWithinCvsFlagMask covers one bit per sub-layer, starting at StdVideoH265HrdFixedPicRateWithinCvsFlagShift.
	StdVideoH265HrdFixedPicRateWithinCvsFlagMask  StdVideoH265HrdFlags = 0xff << 12
	StdVideoH265HrdFixedPicRateWithinCvsFlagShift                      = 12
	// StdVideoH265HrdLowDelayHrdFlagMask covers one bit per sub-layer, starting at StdVideoH265HrdLowDelayHrdFlagShift.
	StdVideoH265HrdLowDelayHrdFlagMask  StdVideoH265HrdFlags = 0xff << 20
	StdVideoH265HrdLowDelayHrdFlagShift                      = 20
)

// StdVideoH265HrdParameters mirrors the C struct of the same name.
type StdVideoH265HrdParameters struct {
	Flags                                  StdVideoH265HrdFlags
	TickDivisorMinus2                      uint8
	DuCpbRemovalDelayIncrementLengthMinus1 uint8
	DpbOutputDelayDuLengthMinus1           uint8
	BitRateScale                           uint8
	CpbSizeScale                           uint8
	CpbSizeDuScale                         uint8
	InitialCpbRemovalDelayLengthMinus1     uint8
	AuCpbRemovalDelayLengthMinus1          uint8
	DpbOutputDelayLengthMinus1             uint8
	CpbCntMinus1                           [StdVideoH265SublayersListSize]uint8
	ElementalDurationInTcMinus1            [StdVideoH265SublayersListSize]uint16
	Reserved                               [3]uint16
	SubLayerHrdParametersNal               *StdVideoH265SubLayerHrdParameters
	SubLayerHrdParametersVcl               *StdVideoH265SubLayerHrdParameters
}

// StdVideoH265VpsFlags holds the bit field of the C struct of the same name.
type StdVideoH265VpsFlags uint32

const (
	StdVideoH265VpsVpsTemporalIdNestingFlag           StdVideoH265VpsFlags = 1 << 0
	StdVideoH265VpsVpsSubLayerOrderingInfoPresentFlag StdVideoH265VpsFlags = 1 << 1
	StdVideoH265VpsVpsTimingInfoPresentFlag           StdVideoH265VpsFlags = 1 << 2
	StdVideoH265VpsVpsPocProportionalToTimingFlag     StdVideoH265VpsFlags = 1 << 3
)

// StdVideoH265ProfileTierLevelFlags holds the bit field of the C struct of the same name.
type StdVideoH265ProfileTierLevelFlags uint32

const (
	StdVideoH265ProfileTierLevelGeneralTierFlag                StdVideoH265ProfileTierLevelFlags = 1 << 0
	StdVideoH265ProfileTierLevelGeneralProgressiveSourceFlag   StdVideoH265ProfileTierLevelFlags = 1 << 1
	StdVideoH265ProfileTierLevelGeneralInterlacedSourceFlag    StdVideoH265ProfileTierLevelFlags = 1 << 2
	StdVideoH265ProfileTierLevelGeneralNonPackedConstraintFlag StdVideoH265ProfileTierLevelFlags = 1 << 3
	StdVideoH265ProfileTierLevelGeneralFrameOnlyConstraintFlag StdVideoH265ProfileTierLevelFlags = 1 << 4
)

// StdVideoH265ProfileTierLevel mirrors the C struct of the same name.
type StdVideoH265ProfileTierLevel struct {
	Flags             StdVideoH265ProfileTierLevelFlags
	GeneralProfileIdc StdVideoH265ProfileIdc
	GeneralLevelIdc   StdVideoH265LevelIdc
}

// StdVideoH265VideoParameterSet mirrors the C struct of the same name.
type StdVideoH265VideoParameterSet struct {
	Flags                       StdVideoH265VpsFlags
	VpsVideoParameterSetId      uint8
	VpsMaxSubLayersMinus1       uint8
	Reserved1                   uint8
	Reserved2                   uint8
	VpsNumUnitsInTick           uint32
	VpsTimeScale                uint32
	VpsNumTicksPocDiffOneMinus1 uint32
	Reserved3                   uint32
	DecPicBufMgr                *StdVideoH265DecPicBufMgr
	HrdParameters               *StdVideoH265HrdParameters
	ProfileTierLevel            *StdVideoH265ProfileTierLevel
}

// StdVideoH265ScalingLists mirrors the C struct of the same name.
type StdVideoH265ScalingLists struct {
	ScalingList4x4         [StdVideoH265ScalingList4x4NumLists][StdVideoH265ScalingList4x4NumElements]uint8
	ScalingList8x8         [StdVideoH265ScalingList8x8NumLists][StdVideoH265ScalingList8x8NumElements]uint8
	ScalingList16x16       [StdVideoH265ScalingList16x16NumLists][StdVideoH265ScalingList16x16NumElements]uint8
	ScalingList32x32       [StdVideoH265ScalingList32x32NumLists][StdVideoH265ScalingList32x32NumElements]uint8
	ScalingListDCCoef16x16 [StdVideoH265ScalingList16x16NumLists]uint8
	ScalingListDCCoef32x32 [StdVideoH265ScalingList32x32NumLists]uint8
}

// StdVideoH265SpsVuiFlags holds the bit field of the C struct of the same name.
type StdVideoH265SpsVuiFlags uint32

const (
	StdVideoH265SpsVuiAspectRatioInfoPresentFlag         StdVideoH265SpsVuiFlags = 1 << 0
	StdVideoH265SpsVuiOverscanInfoPresentFlag            StdVideoH265SpsVuiFlags = 1 << 1
	StdVideoH265SpsVuiOverscanAppropriateFlag            StdVideoH265SpsVuiFlags = 1 << 2
	StdVideoH265SpsVuiVideoSignalTypePresentFlag         StdVideoH265SpsVuiFlags = 1 << 3
	StdVideoH265SpsVuiVideoFullRangeFlag                 StdVideoH265SpsVuiFlags = 1 << 4
	StdVideoH265SpsVuiColourDescriptionPresentFlag       StdVideoH265SpsVuiFlags = 1 << 5
	StdVideoH265SpsVuiChromaLocInfoPresentFlag           StdVideoH265SpsVuiFlags = 1 << 6
	StdVideoH265SpsVuiNeutralChromaIndicationFlag        StdVideoH265SpsVuiFlags = 1 << 7
	StdVideoH265SpsVuiFieldSeqFlag                       StdVideoH265SpsVuiFlags = 1 << 8
	StdVideoH265SpsVuiFrameFieldInfoPresentFlag          StdVideoH265SpsVuiFlags = 1 << 9
	StdVideoH265SpsVuiDefaultDisplayWindowFlag           StdVideoH265SpsVuiFlags = 1 << 10
	StdVideoH265SpsVuiVuiTimingInfoPresentFlag           StdVideoH265SpsVuiFlags = 1 << 11
	StdVideoH265SpsVuiVuiPocProportionalToTimingFlag     StdVideoH265SpsVuiFlags = 1 << 12
	StdVideoH265SpsVuiVuiHrdParametersPresentFlag        StdVideoH265SpsVuiFlags = 1 << 13
	StdVideoH265SpsVuiBitstreamRestrictionFlag           StdVideoH265SpsVuiFlags = 1 << 14
	StdVideoH265SpsVuiTilesFixedStructureFlag            StdVideoH265SpsVuiFlags = 1 << 15
	StdVideoH265SpsVuiMotionVectorsOverPicBoundariesFlag StdVideoH265SpsVuiFlags = 1 << 16
	StdVideoH265SpsVuiRestrictedRefPicListsFlag          StdVideoH265SpsVuiFlags = 1 << 17
)

// StdVideoH265SequenceParameterSetVui mirrors the C struct of the same name.
type StdVideoH265SequenceParameterSetVui struct {
	Flags                          StdVideoH265SpsVuiFlags
	AspectRatioIdc                 StdVideoH265AspectRatioIdc
	SarWidth                       uint16
	SarHeight                      uint16
	VideoFormat                    uint8
	ColourPrimaries                uint8
	TransferCharacteristics        uint8
	MatrixCoeffs                   uint8
	ChromaSampleLocTypeTopField    uint8
	ChromaSampleLocTypeBottomField uint8
	Reserved1                      uint8
	Reserved2                      uint8
	DefDispWinLeftOffset           uint16
	DefDispWinRightOffset          uint16
	DefDispWinTopOffset            uint16
	DefDispWinBottomOffset         uint16
	VuiNumUnitsInTick              uint32
	VuiTimeScale                   uint32
	VuiNumTicksPocDiffOneMinus1    uint32
	MinSpatialSegmentationIdc      uint16
	Reserved3                      uint16
	MaxBytesPerPicDenom            uint8
	MaxBitsPerMinCuDenom           uint8
	Log2MaxMvLengthHorizontal      uint8
	Log2MaxMvLengthVertical        uint8
	HrdParameters                  *StdVideoH265HrdParameters
}

// StdVideoH265PredictorPaletteEntries mirrors the C struct of the same name.
type StdVideoH265PredictorPaletteEntries struct {
	PredictorPaletteEntries [StdVideoH265PredictorPaletteComponentsListSize][StdVideoH265PredictorPaletteCompEntriesListSize]uint16
}

// StdVideoH265SpsFlags holds the bit field of the C struct of the same name.
type StdVideoH265SpsFlags uint32

const (
	StdVideoH265SpsSpsTemporalIdNestingFlag                   StdVideoH265SpsFlags = 1 << 0
	StdVideoH265SpsSeparateColourPlaneFlag                    StdVideoH265SpsFlags = 1 << 1
	StdVideoH265SpsConformanceWindowFlag                      StdVideoH265SpsFlags = 1 << 2
	StdVideoH265SpsSpsSubLayerOrderingInfoPresentFlag         StdVideoH265SpsFlags = 1 << 3
	StdVideoH265SpsScalingListEnabledFlag                     StdVideoH265SpsFlags = 1 << 4
	StdVideoH265SpsSpsScalingListDataPresentFlag              StdVideoH265SpsFlags = 1 << 5
	StdVideoH265SpsAmpEnabledFlag                             StdVideoH265SpsFlags = 1 << 6
	StdVideoH265SpsSampleAdaptiveOffsetEnabledFlag            StdVideoH265SpsFlags = 1 << 7
	StdVideoH265SpsPcmEnabledFlag                             StdVideoH265SpsFlags = 1 << 8
	StdVideoH265SpsPcmLoopFilterDisabledFlag                  StdVideoH265SpsFlags = 1 << 9
	StdVideoH265SpsLongTermRefPicsPresentFlag                 StdVideoH265SpsFlags = 1 << 10
	StdVideoH265SpsSpsTemporalMvpEnabledFlag                  StdVideoH265SpsFlags = 1 << 11
	StdVideoH265SpsStrongIntraSmoothingEnabledFlag            StdVideoH265SpsFlags = 1 << 12
	StdVideoH265SpsVuiParametersPresentFlag                   StdVideoH265SpsFlags = 1 << 13
	StdVideoH265SpsSpsExtensionPresentFlag                    StdVideoH265SpsFlags = 1 << 14
	StdVideoH265SpsSpsRangeExtensionFlag                      StdVideoH265SpsFlags = 1 << 15
	StdVideoH265SpsTransformSkipRotationEnabledFlag           StdVideoH265SpsFlags = 1 << 16
	StdVideoH265SpsTransformSkipContextEnabledFlag            StdVideoH265SpsFlags = 1 << 17
	StdVideoH265SpsImplicitRdpcmEnabledFlag                   StdVideoH265SpsFlags = 1 << 18
	StdVideoH265SpsExplicitRdpcmEnabledFlag                   StdVideoH265SpsFlags = 1 << 19
	StdVideoH265SpsExtendedPrecisionProcessingFlag            StdVideoH265SpsFlags = 1 << 20
	StdVideoH265SpsIntraSmoothingDisabledFlag                 StdVideoH265SpsFlags = 1 << 21
	StdVideoH265SpsHighPrecisionOffsetsEnabledFlag            StdVideoH265SpsFlags = 1 << 22
	StdVideoH265SpsPersistentRiceAdaptationEnabledFlag        StdVideoH265SpsFlags = 1 << 23
	StdVideoH265SpsCabacBypassAlignmentEnabledFlag            StdVideoH265SpsFlags = 1 << 24
	StdVideoH265SpsSpsSccExtensionFlag                        StdVideoH265SpsFlags = 1 << 25
	StdVideoH265SpsSpsCurrPicRefEnabledFlag                   StdVideoH265SpsFlags = 1 << 26
	StdVideoH265SpsPaletteModeEnabledFlag                     StdVideoH265SpsFlags = 1 << 27
	StdVideoH265SpsSpsPalettePredictorInitializersPresentFlag StdVideoH265SpsFlags = 1 << 28
	StdVideoH265SpsIntraBoundaryFilteringDisabledFlag         StdVideoH265SpsFlags = 1 << 29
)

// StdVideoH265ShortTermRefPicSetFlags holds the bit field of the C struct of the same name.
type StdVideoH265ShortTermRefPicSetFlags uint32

const (
	StdVideoH265ShortTermRefPicSetInterRefPicSetPredictionFlag StdVideoH265ShortTermRefPicSetFlags = 1 << 0
	StdVideoH265ShortTermRefPicSetDeltaRpsSignFlag             StdVideoH265ShortTermRefPicSetFlags = 1 << 1
)

// StdVideoH265ShortTermRefPicSet mirrors the C struct of the same name.
type StdVideoH265ShortTermRefPicSet struct {
	Flags               StdVideoH265ShortTermRefPicSetFlags
	DeltaIdxMinus1      uint32
	UseDeltaFlag        uint16
	AbsDeltaRpsMinus1   uint16
	UsedByCurrPicFlag   uint16
	UsedByCurrPicS0Flag uint16
	UsedByCurrPicS1Flag uint16
	Reserved1           uint16
	Reserved2           uint8
	Reserved3           uint8
	NumNegativePics     uint8
	NumPositivePics     uint8
	DeltaPocS0Minus1    [StdVideoH265MaxDpbSize]uint16
	DeltaPocS1Minus1    [StdVideoH265MaxDpbSize]uint16
}

// StdVideoH265LongTermRefPicsSps mirrors the C struct of the same name.
type StdVideoH265LongTermRefPicsSps struct {
	UsedByCurrPicLtSpsFlag uint32
	LtRefPicPocLsbSps      [StdVideoH265MaxLongTermRefPicsSps]uint32
}

// StdVideoH265SequenceParameterSet mirrors the C struct of the same name.
type StdVideoH265SequenceParameterSet struct {
	Flags                                    StdVideoH265SpsFlags
	ChromaFormatIdc                          StdVideoH265ChromaFormatIdc
	PicWidthInLumaSamples                    uint32
	PicHeightInLumaSamples                   uint32
	SpsVideoParameterSetId                   uint8
	SpsMaxSubLayersMinus1                    uint8
	SpsSeqParameterSetId                     uint8
	BitDepthLumaMinus8                       uint8
	BitDepthChromaMinus8                     uint8
	Log2MaxPicOrderCntLsbMinus4              uint8
	Log2MinLumaCodingBlockSizeMinus3         uint8
	Log2DiffMaxMinLumaCodingBlockSize        uint8
	Log2MinLumaTransformBlockSizeMinus2      uint8
	Log2DiffMaxMinLumaTransformBlockSize     uint8
	MaxTransformHierarchyDepthInter          uint8
	MaxTransformHierarchyDepthIntra          uint8
	NumShortTermRefPicSets                   uint8
	NumLongTermRefPicsSps                    uint8
	PcmSampleBitDepthLumaMinus1              uint8
	PcmSampleBitDepthChromaMinus1            uint8
	Log2MinPcmLumaCodingBlockSizeMinus3      uint8
	Log2DiffMaxMinPcmLumaCodingBlockSize     uint8
	Reserved1                                uint8
	Reserved2                                uint8
	PaletteMaxSize                           uint8
	DeltaPaletteMaxPredictorSize             uint8
	MotionVectorResolutionControlIdc         uint8
	SpsNumPalettePredictorInitializersMinus1 uint8
	ConfWinLeftOffset                        uint32
	ConfWinRightOffset                       uint32
	ConfWinTopOffset                         uint32
	ConfWinBottomOffset                      uint32
	ProfileTierLevel                         *StdVideoH265ProfileTierLevel
	DecPicBufMgr                             *StdVideoH265DecPicBufMgr
	ScalingLists                             *StdVideoH265ScalingLists
	ShortTermRefPicSet                       *StdVideoH265ShortTermRefPicSet
	LongTermRefPicsSps                       *StdVideoH265LongTermRefPicsSps
	SequenceParameterSetVui                  *StdVideoH265SequenceParameterSetVui
	PredictorPaletteEntries                  *StdVideoH265PredictorPaletteEntries
}

// StdVideoH265PpsFlags holds the bit field of the C struct of the same name.
type StdVideoH265PpsFlags uint32

const (
	StdVideoH265PpsDependentSliceSegmentsEnabledFlag          StdVideoH265PpsFlags = 1 << 0
	StdVideoH265PpsOutputFlagPresentFlag                      StdVideoH265PpsFlags = 1 << 1
	StdVideoH265PpsSignDataHidingEnabledFlag                  StdVideoH265PpsFlags = 1 << 2
	StdVideoH265PpsCabacInitPresentFlag                       StdVideoH265PpsFlags = 1 << 3
	StdVideoH265PpsConstrainedIntraPredFlag                   StdVideoH265PpsFlags = 1 << 4
	StdVideoH265PpsTransformSkipEnabledFlag                   StdVideoH265PpsFlags = 1 << 5
	StdVideoH265PpsCuQpDeltaEnabledFlag                       StdVideoH265PpsFlags = 1 << 6
	StdVideoH265PpsPpsSliceChromaQpOffsetsPresentFlag         StdVideoH265PpsFlags = 1 << 7
	StdVideoH265PpsWeightedPredFlag                           StdVideoH265PpsFlags = 1 << 8
	StdVideoH265PpsWeightedBipredFlag                         StdVideoH265PpsFlags = 1 << 9
	StdVideoH265PpsTransquantBypassEnabledFlag                StdVideoH265PpsFlags = 1 << 10
	StdVideoH265PpsTilesEnabledFlag                           StdVideoH265PpsFlags = 1 << 11
	StdVideoH265PpsEntropyCodingSyncEnabledFlag               StdVideoH265PpsFlags = 1 << 12
	StdVideoH265PpsUniformSpacingFlag                         StdVideoH265PpsFlags = 1 << 13
	StdVideoH265PpsLoopFilterAcrossTilesEnabledFlag           StdVideoH265PpsFlags = 1 << 14
	StdVideoH265PpsPpsLoopFilterAcrossSlicesEnabledFlag       StdVideoH265PpsFlags = 1 << 15
	StdVideoH265PpsDeblockingFilterControlPresentFlag         StdVideoH265PpsFlags = 1 << 16
	StdVideoH265PpsDeblockingFilterOverrideEnabledFlag        StdVideoH265PpsFlags = 1 << 17
	StdVideoH265PpsPpsDeblockingFilterDisabledFlag            StdVideoH265PpsFlags = 1 << 18
	StdVideoH265PpsPpsScalingListDataPresentFlag              StdVideoH265PpsFlags = 1 << 19
	StdVideoH265PpsListsModificationPresentFlag               StdVideoH265PpsFlags = 1 << 20
	StdVideoH265PpsSliceSegmentHeaderExtensionPresentFlag     StdVideoH265PpsFlags = 1 << 21
	StdVideoH265PpsPpsExtensionPresentFlag                    StdVideoH265PpsFlags = 1 << 22
	StdVideoH265PpsCrossComponentPredictionEnabledFlag        StdVideoH265PpsFlags = 1 << 23
	StdVideoH265PpsChromaQpOffsetListEnabledFlag              StdVideoH265PpsFlags = 1 << 24
	StdVideoH265PpsPpsCurrPicRefEnabledFlag                   StdVideoH265PpsFlags = 1 << 25
	StdVideoH265PpsResidualAdaptiveColourTransformEnabledFlag StdVideoH265PpsFlags = 1 << 26
	StdVideoH265PpsPpsSliceActQpOffsetsPresentFlag            StdVideoH265PpsFlags = 1 << 27
	StdVideoH265PpsPpsPalettePredictorInitializersPresentFlag StdVideoH265PpsFlags = 1 << 28
	StdVideoH265PpsMonochromePaletteFlag                      StdVideoH265PpsFlags = 1 << 29
	StdVideoH265PpsPpsRangeExtensionFlag                      StdVideoH265PpsFlags = 1 << 30
)

// StdVideoH265PictureParameterSet mirrors the C struct of the same name.
type StdVideoH265PictureParameterSet struct {
	Flags                               StdVideoH265PpsFlags
	PpsPicParameterSetId                uint8
	PpsSeqParameterSetId                uint8
	SpsVideoParameterSetId              uint8
	NumExtraSliceHeaderBits             uint8
	NumRefIdxL0DefaultActiveMinus1      uint8
	NumRefIdxL1DefaultActiveMinus1      uint8
	InitQpMinus26                       int8
	DiffCuQpDeltaDepth                  uint8
	PpsCbQpOffset                       int8
	PpsCrQpOffset                       int8
	PpsBetaOffsetDiv2                   int8
	PpsTcOffsetDiv2                     int8
	Log2ParallelMergeLevelMinus2        uint8
	Log2MaxTransformSkipBlockSizeMinus2 uint8
	DiffCuChromaQpOffsetDepth           uint8
	ChromaQpOffsetListLenMinus1         uint8
	CbQpOffsetList                      [StdVideoH265ChromaQpOffsetListSize]int8
	CrQpOffsetList                      [StdVideoH265ChromaQpOffsetListSize]int8
	Log2SaoOffsetScaleLuma              uint8
	Log2SaoOffsetScaleChroma            uint8
	PpsActYQpOffsetPlus5                int8
	PpsActCbQpOffsetPlus5               int8
	PpsActCrQpOffsetPlus3               int8
	PpsNumPalettePredictorInitializers  uint8
	LumaBitDepthEntryMinus8             uint8
	ChromaBitDepthEntryMinus8           uint8
	NumTileColumnsMinus1                uint8
	NumTileRowsMinus1                   uint8
	Reserved1                           uint8
	Reserved2                           uint8
	ColumnWidthMinus1                   [StdVideoH265ChromaQpOffsetTileColsListSize]uint16
	RowHeightMinus1                     [StdVideoH265ChromaQpOffsetTileRowsListSize]uint16
	Reserved3                           uint32
	ScalingLists                        *StdVideoH265ScalingLists
	PredictorPaletteEntries             *StdVideoH265PredictorPaletteEntries
}

// Array sizes and special values of vulkan_video_codec_h265std_decode.h.
const (
	StdVideoDecodeH265RefPicSetListSize = 8
)

// StdVideoDecodeH265PictureInfoFlags holds the bit field of the C struct of the same name.
type StdVideoDecodeH265PictureInfoFlags uint32

const (
	StdVideoDecodeH265PictureInfoIrapPicFlag               StdVideoDecodeH265PictureInfoFlags = 1 << 0
	StdVideoDecodeH265PictureInfoIdrPicFlag                StdVideoDecodeH265PictureInfoFlags = 1 << 1
	StdVideoDecodeH265PictureInfoIsReferenceFlag           StdVideoDecodeH265PictureInfoFlags = 1 << 2
	StdVideoDecodeH265PictureInfoShortTermRefPicSetSpsFlag StdVideoDecodeH265PictureInfoFlags = 1 << 3
)

// StdVideoDecodeH265PictureInfo mirrors the C struct of the same name.
type StdVideoDecodeH265PictureInfo struct {
	Flags                        StdVideoDecodeH265PictureInfoFlags
	SpsVideoParameterSetId       uint8
	PpsSeqParameterSetId         uint8
	PpsPicParameterSetId         uint8
	NumDeltaPocsOfRefRpsIdx      uint8
	PicOrderCntVal               int32
	NumBitsForSTRefPicSetInSlice uint16
	Reserved                     uint16
	RefPicSetStCurrBefore        [StdVideoDecodeH265RefPicSetListSize]uint8
	RefPicSetStCurrAfter         [StdVideoDecodeH265RefPicSetListSize]uint8
	RefPicSetLtCurr              [StdVideoDecodeH265RefPicSetListSize]uint8
}

// StdVideoDecodeH265ReferenceInfoFlags holds the bit field of the C struct of the same name.
type StdVideoDecodeH265ReferenceInfoFlags uint32

const (
	StdVideoDecodeH265ReferenceInfoUsedForLongTermReferenceFlag StdVideoDecodeH265ReferenceInfoFlags = 1 << 0
	StdVideoDecodeH265ReferenceInfoUnusedForReferenceFlag       StdVideoDecodeH265ReferenceInfoFlags = 1 << 1
)

// StdVideoDecodeH265ReferenceInfo mirrors the C struct of the same name.
type StdVideoDecodeH265ReferenceInfo struct {
	Flags          StdVideoDecodeH265ReferenceInfoFlags
	PicOrderCntVal int32
}

// StdVideoEncodeH265WeightTableFlags mirrors the C struct of the same name.
type StdVideoEncodeH265WeightTableFlags struct {
	LumaWeightL0Flag   uint16
	ChromaWeightL0Flag uint16
	LumaWeightL1Flag   uint16
	ChromaWeightL1Flag uint16
}

// StdVideoEncodeH265WeightTable mirrors the C struct of the same name.
type StdVideoEncodeH265WeightTable struct {
	Flags                      StdVideoEncodeH265WeightTableFlags
	LumaLog2WeightDenom        uint8
	DeltaChromaLog2WeightDenom int8
	DeltaLumaWeightL0          [StdVideoH265MaxNumListRef]int8
	LumaOffsetL0               [StdVideoH265MaxNumListRef]int8
	DeltaChromaWeightL0        [StdVideoH265MaxNumListRef][StdVideoH265MaxChromaPlanes]int8
	DeltaChromaOffsetL0        [StdVideoH265MaxNumListRef][StdVideoH265MaxChromaPlanes]int8
	DeltaLumaWeightL1          [StdVideoH265MaxNumListRef]int8
	LumaOffsetL1               [StdVideoH265MaxNumListRef]int8
	DeltaChromaWeightL1        [StdVideoH265MaxNumListRef][StdVideoH265MaxChromaPlanes]int8
	DeltaChromaOffsetL1        [StdVideoH265MaxNumListRef][StdVideoH265MaxChromaPlanes]int8
}

// StdVideoEncodeH265SliceSegmentHeaderFlags holds the bit field of the C struct of the same name.
type StdVideoEncodeH265SliceSegmentHeaderFlags uint32

const (
	StdVideoEncodeH265SliceSegmentHeaderFirstSliceSegmentInPicFlag             StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 0
	StdVideoEncodeH265SliceSegmentHeaderDependentSliceSegmentFlag              StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 1
	StdVideoEncodeH265SliceSegmentHeaderSliceSaoLumaFlag                       StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 2
	StdVideoEncodeH265SliceSegmentHeaderSliceSaoChromaFlag                     StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 3
	StdVideoEncodeH265SliceSegmentHeaderNumRefIdxActiveOverrideFlag            StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 4
	StdVideoEncodeH265SliceSegmentHeaderMvdL1ZeroFlag                          StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 5
	StdVideoEncodeH265SliceSegmentHeaderCabacInitFlag                          StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 6
	StdVideoEncodeH265SliceSegmentHeaderCuChromaQpOffsetEnabledFlag            StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 7
	StdVideoEncodeH265SliceSegmentHeaderDeblockingFilterOverrideFlag           StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 8
	StdVideoEncodeH265SliceSegmentHeaderSliceDeblockingFilterDisabledFlag      StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 9
	StdVideoEncodeH265SliceSegmentHeaderCollocatedFromL0Flag                   StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 10
	StdVideoEncodeH265SliceSegmentHeaderSliceLoopFilterAcrossSlicesEnabledFlag StdVideoEncodeH265SliceSegmentHeaderFlags = 1 << 11
)

// StdVideoEncodeH265SliceSegmentHeader mirrors the C struct of the same name.
type StdVideoEncodeH265SliceSegmentHeader struct {
	Flags               StdVideoEncodeH265SliceSegmentHeaderFlags
	SliceType           StdVideoH265SliceType
	SliceSegmentAddress uint32
	CollocatedRefIdx    uint8
	MaxNumMergeCand     uint8
	SliceCbQpOffset     int8
	SliceCrQpOffset     int8
	SliceBetaOffsetDiv2 int8
	SliceTcOffsetDiv2   int8
	SliceActYQpOffset   int8
	SliceActCbQpOffset  int8
	SliceActCrQpOffset  int8
	SliceQpDelta        int8
	Reserved1           uint16
	WeightTable         *StdVideoEncodeH265WeightTable
}

// StdVideoEncodeH265ReferenceListsInfoFlags holds the bit field of the C struct of the same name.
type StdVideoEncodeH265ReferenceListsInfoFlags uint32

const (
	StdVideoEncodeH265ReferenceListsInfoRefPicListModificationFlagL0Flag StdVideoEncodeH265ReferenceListsInfoFlags = 1 << 0
	StdVideoEncodeH265ReferenceListsInfoRefPicListModificationFlagL1Flag StdVideoEncodeH265ReferenceListsInfoFlags = 1 << 1
)

// StdVideoEncodeH265ReferenceListsInfo mirrors the C struct of the same name.
type StdVideoEncodeH265ReferenceListsInfo struct {
	Flags                   StdVideoEncodeH265ReferenceListsInfoFlags
	NumRefIdxL0ActiveMinus1 uint8
	NumRefIdxL1ActiveMinus1 uint8
	RefPicList0             [StdVideoH265MaxNumListRef]uint8
	RefPicList1             [StdVideoH265MaxNumListRef]uint8
	ListEntryL0             [StdVideoH265MaxNumListRef]uint8
	ListEntryL1             [StdVideoH265MaxNumListRef]uint8
}

// StdVideoEncodeH265PictureInfoFlags holds the bit field of the C struct of the same name.
type StdVideoEncodeH265PictureInfoFlags uint32

const (
	StdVideoEncodeH265PictureInfoIsReferenceFlag              StdVideoEncodeH265PictureInfoFlags = 1 << 0
	StdVideoEncodeH265PictureInfoIrapPicFlag                  StdVideoEncodeH265PictureInfoFlags = 1 << 1
	StdVideoEncodeH265PictureInfoUsedForLongTermReferenceFlag StdVideoEncodeH265PictureInfoFlags = 1 << 2
	StdVideoEncodeH265PictureInfoDiscardableFlag              StdVideoEncodeH265PictureInfoFlags = 1 << 3
	StdVideoEncodeH265PictureInfoCrossLayerBlaFlag            StdVideoEncodeH265PictureInfoFlags = 1 << 4
	StdVideoEncodeH265PictureInfoPicOutputFlag                StdVideoEncodeH265PictureInfoFlags = 1 << 5
	StdVideoEncodeH265PictureInfoNoOutputOfPriorPicsFlag      StdVideoEncodeH265PictureInfoFlags = 1 << 6
	StdVideoEncodeH265PictureInfoShortTermRefPicSetSpsFlag    StdVideoEncodeH265PictureInfoFlags = 1 << 7
	StdVideoEncodeH265PictureInfoSliceTemporalMvpEnabledFlag  StdVideoEncodeH265PictureInfoFlags = 1 << 8
)

// StdVideoEncodeH265LongTermRefPics mirrors the C struct of the same name.
type StdVideoEncodeH265LongTermRefPics struct {
	NumLongTermSps         uint8
	NumLongTermPics        uint8
	LtIdxSps               [StdVideoH265MaxLongTermRefPicsSps]uint8
	PocLsbLt               [StdVideoH265MaxLongTermPics]uint8
	UsedByCurrPicLtFlag    uint16
	DeltaPocMsbPresentFlag [StdVideoH265MaxDeltaPoc]uint8
	DeltaPocMsbCycleLt     [StdVideoH265MaxDeltaPoc]uint8
}

// StdVideoEncodeH265PictureInfo mirrors the C struct of the same name.
type StdVideoEncodeH265PictureInfo struct {
	Flags                  StdVideoEncodeH265PictureInfoFlags
	PicType                StdVideoH265PictureType
	SpsVideoParameterSetId uint8
	PpsSeqParameterSetId   uint8
	PpsPicParameterSetId   uint8
	ShortTermRefPicSetIdx  uint8
	PicOrderCntVal         int32
	TemporalId             uint8
	Reserved1              [7]uint8
	RefLists               *StdVideoEncodeH265ReferenceListsInfo
	ShortTermRefPicSet     *StdVideoH265ShortTermRefPicSet
	LongTermRefPics        *StdVideoEncodeH265LongTermRefPics
}

// StdVideoEncodeH265ReferenceInfoFlags holds the bit field of the C struct of the same name.
type StdVideoEncodeH265ReferenceInfoFlags uint32

const (
	StdVideoEncodeH265ReferenceInfoUsedForLongTermReferenceFlag StdVideoEncodeH265ReferenceInfoFlags = 1 << 0
	StdVideoEncodeH265ReferenceInfoUnusedForReferenceFlag       StdVideoEncodeH265ReferenceInfoFlags = 1 << 1
)

// StdVideoEncodeH265ReferenceInfo mirrors the C struct of the same name.
type StdVideoEncodeH265ReferenceInfo struct {
	Flags          StdVideoEncodeH265ReferenceInfoFlags
	PicType        StdVideoH265PictureType
	PicOrderCntVal int32
	TemporalId     uint8
}
