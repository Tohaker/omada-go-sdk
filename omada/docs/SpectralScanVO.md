# SpectralScanVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FrequencyPoints2g** | Pointer to [**[]FrequencyPointVO**](FrequencyPointVO.md) | Frequency probability points for the 2.4 GHz band | [optional] 
**FrequencyPoints5g** | Pointer to [**[]FrequencyPointVO**](FrequencyPointVO.md) | Frequency probability points for the 5 GHz band | [optional] 
**FrequencyPoints6g** | Pointer to [**[]FrequencyPointVO**](FrequencyPointVO.md) | Frequency probability points for the 6 GHz band | [optional] 
**Length** | Pointer to **int32** | Number of RSSI samples in the scan | [optional] 
**MaxRssi** | Pointer to **int32** | Maximum RSSI value in the spectral scan | [optional] 
**MinRssi** | Pointer to **int32** | Minimum RSSI value in the spectral scan | [optional] 
**ScanStatus** | Pointer to **int32** | Spectral scan status | [optional] 

## Methods

### NewSpectralScanVO

`func NewSpectralScanVO() *SpectralScanVO`

NewSpectralScanVO instantiates a new SpectralScanVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpectralScanVOWithDefaults

`func NewSpectralScanVOWithDefaults() *SpectralScanVO`

NewSpectralScanVOWithDefaults instantiates a new SpectralScanVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrequencyPoints2g

`func (o *SpectralScanVO) GetFrequencyPoints2g() []FrequencyPointVO`

GetFrequencyPoints2g returns the FrequencyPoints2g field if non-nil, zero value otherwise.

### GetFrequencyPoints2gOk

`func (o *SpectralScanVO) GetFrequencyPoints2gOk() (*[]FrequencyPointVO, bool)`

GetFrequencyPoints2gOk returns a tuple with the FrequencyPoints2g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrequencyPoints2g

`func (o *SpectralScanVO) SetFrequencyPoints2g(v []FrequencyPointVO)`

SetFrequencyPoints2g sets FrequencyPoints2g field to given value.

### HasFrequencyPoints2g

`func (o *SpectralScanVO) HasFrequencyPoints2g() bool`

HasFrequencyPoints2g returns a boolean if a field has been set.

### GetFrequencyPoints5g

`func (o *SpectralScanVO) GetFrequencyPoints5g() []FrequencyPointVO`

GetFrequencyPoints5g returns the FrequencyPoints5g field if non-nil, zero value otherwise.

### GetFrequencyPoints5gOk

`func (o *SpectralScanVO) GetFrequencyPoints5gOk() (*[]FrequencyPointVO, bool)`

GetFrequencyPoints5gOk returns a tuple with the FrequencyPoints5g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrequencyPoints5g

`func (o *SpectralScanVO) SetFrequencyPoints5g(v []FrequencyPointVO)`

SetFrequencyPoints5g sets FrequencyPoints5g field to given value.

### HasFrequencyPoints5g

`func (o *SpectralScanVO) HasFrequencyPoints5g() bool`

HasFrequencyPoints5g returns a boolean if a field has been set.

### GetFrequencyPoints6g

`func (o *SpectralScanVO) GetFrequencyPoints6g() []FrequencyPointVO`

GetFrequencyPoints6g returns the FrequencyPoints6g field if non-nil, zero value otherwise.

### GetFrequencyPoints6gOk

`func (o *SpectralScanVO) GetFrequencyPoints6gOk() (*[]FrequencyPointVO, bool)`

GetFrequencyPoints6gOk returns a tuple with the FrequencyPoints6g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrequencyPoints6g

`func (o *SpectralScanVO) SetFrequencyPoints6g(v []FrequencyPointVO)`

SetFrequencyPoints6g sets FrequencyPoints6g field to given value.

### HasFrequencyPoints6g

`func (o *SpectralScanVO) HasFrequencyPoints6g() bool`

HasFrequencyPoints6g returns a boolean if a field has been set.

### GetLength

`func (o *SpectralScanVO) GetLength() int32`

GetLength returns the Length field if non-nil, zero value otherwise.

### GetLengthOk

`func (o *SpectralScanVO) GetLengthOk() (*int32, bool)`

GetLengthOk returns a tuple with the Length field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLength

`func (o *SpectralScanVO) SetLength(v int32)`

SetLength sets Length field to given value.

### HasLength

`func (o *SpectralScanVO) HasLength() bool`

HasLength returns a boolean if a field has been set.

### GetMaxRssi

`func (o *SpectralScanVO) GetMaxRssi() int32`

GetMaxRssi returns the MaxRssi field if non-nil, zero value otherwise.

### GetMaxRssiOk

`func (o *SpectralScanVO) GetMaxRssiOk() (*int32, bool)`

GetMaxRssiOk returns a tuple with the MaxRssi field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxRssi

`func (o *SpectralScanVO) SetMaxRssi(v int32)`

SetMaxRssi sets MaxRssi field to given value.

### HasMaxRssi

`func (o *SpectralScanVO) HasMaxRssi() bool`

HasMaxRssi returns a boolean if a field has been set.

### GetMinRssi

`func (o *SpectralScanVO) GetMinRssi() int32`

GetMinRssi returns the MinRssi field if non-nil, zero value otherwise.

### GetMinRssiOk

`func (o *SpectralScanVO) GetMinRssiOk() (*int32, bool)`

GetMinRssiOk returns a tuple with the MinRssi field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinRssi

`func (o *SpectralScanVO) SetMinRssi(v int32)`

SetMinRssi sets MinRssi field to given value.

### HasMinRssi

`func (o *SpectralScanVO) HasMinRssi() bool`

HasMinRssi returns a boolean if a field has been set.

### GetScanStatus

`func (o *SpectralScanVO) GetScanStatus() int32`

GetScanStatus returns the ScanStatus field if non-nil, zero value otherwise.

### GetScanStatusOk

`func (o *SpectralScanVO) GetScanStatusOk() (*int32, bool)`

GetScanStatusOk returns a tuple with the ScanStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScanStatus

`func (o *SpectralScanVO) SetScanStatus(v int32)`

SetScanStatus sets ScanStatus field to given value.

### HasScanStatus

`func (o *SpectralScanVO) HasScanStatus() bool`

HasScanStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


