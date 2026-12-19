# ActivityBaseVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Download** | Pointer to **int64** | Rx traffic of internet | [optional] 
**JitterAvg** | Pointer to **int32** | Average jitter across multiple WAN ports, Unit: ms | [optional] 
**LatencyAvg** | Pointer to **int32** | Average WAN latency, when mode is WAN and device is connected, Unit: ms | [optional] 
**PktLossRateAvg** | Pointer to **float64** | Average packet loss rate across multiple WAN ports | [optional] 
**Time** | Pointer to **int64** | Time | [optional] 
**TotalData** | Pointer to **int64** | Total traffic | [optional] 
**Upload** | Pointer to **int64** | Tx traffic of internet | [optional] 
**WiredCount** | Pointer to **int64** | Number of wireless device | [optional] 
**WirelessCount** | Pointer to **int64** | Number of wireless device | [optional] 

## Methods

### NewActivityBaseVO

`func NewActivityBaseVO() *ActivityBaseVO`

NewActivityBaseVO instantiates a new ActivityBaseVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActivityBaseVOWithDefaults

`func NewActivityBaseVOWithDefaults() *ActivityBaseVO`

NewActivityBaseVOWithDefaults instantiates a new ActivityBaseVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDownload

`func (o *ActivityBaseVO) GetDownload() int64`

GetDownload returns the Download field if non-nil, zero value otherwise.

### GetDownloadOk

`func (o *ActivityBaseVO) GetDownloadOk() (*int64, bool)`

GetDownloadOk returns a tuple with the Download field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownload

`func (o *ActivityBaseVO) SetDownload(v int64)`

SetDownload sets Download field to given value.

### HasDownload

`func (o *ActivityBaseVO) HasDownload() bool`

HasDownload returns a boolean if a field has been set.

### GetJitterAvg

`func (o *ActivityBaseVO) GetJitterAvg() int32`

GetJitterAvg returns the JitterAvg field if non-nil, zero value otherwise.

### GetJitterAvgOk

`func (o *ActivityBaseVO) GetJitterAvgOk() (*int32, bool)`

GetJitterAvgOk returns a tuple with the JitterAvg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJitterAvg

`func (o *ActivityBaseVO) SetJitterAvg(v int32)`

SetJitterAvg sets JitterAvg field to given value.

### HasJitterAvg

`func (o *ActivityBaseVO) HasJitterAvg() bool`

HasJitterAvg returns a boolean if a field has been set.

### GetLatencyAvg

`func (o *ActivityBaseVO) GetLatencyAvg() int32`

GetLatencyAvg returns the LatencyAvg field if non-nil, zero value otherwise.

### GetLatencyAvgOk

`func (o *ActivityBaseVO) GetLatencyAvgOk() (*int32, bool)`

GetLatencyAvgOk returns a tuple with the LatencyAvg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatencyAvg

`func (o *ActivityBaseVO) SetLatencyAvg(v int32)`

SetLatencyAvg sets LatencyAvg field to given value.

### HasLatencyAvg

`func (o *ActivityBaseVO) HasLatencyAvg() bool`

HasLatencyAvg returns a boolean if a field has been set.

### GetPktLossRateAvg

`func (o *ActivityBaseVO) GetPktLossRateAvg() float64`

GetPktLossRateAvg returns the PktLossRateAvg field if non-nil, zero value otherwise.

### GetPktLossRateAvgOk

`func (o *ActivityBaseVO) GetPktLossRateAvgOk() (*float64, bool)`

GetPktLossRateAvgOk returns a tuple with the PktLossRateAvg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPktLossRateAvg

`func (o *ActivityBaseVO) SetPktLossRateAvg(v float64)`

SetPktLossRateAvg sets PktLossRateAvg field to given value.

### HasPktLossRateAvg

`func (o *ActivityBaseVO) HasPktLossRateAvg() bool`

HasPktLossRateAvg returns a boolean if a field has been set.

### GetTime

`func (o *ActivityBaseVO) GetTime() int64`

GetTime returns the Time field if non-nil, zero value otherwise.

### GetTimeOk

`func (o *ActivityBaseVO) GetTimeOk() (*int64, bool)`

GetTimeOk returns a tuple with the Time field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTime

`func (o *ActivityBaseVO) SetTime(v int64)`

SetTime sets Time field to given value.

### HasTime

`func (o *ActivityBaseVO) HasTime() bool`

HasTime returns a boolean if a field has been set.

### GetTotalData

`func (o *ActivityBaseVO) GetTotalData() int64`

GetTotalData returns the TotalData field if non-nil, zero value otherwise.

### GetTotalDataOk

`func (o *ActivityBaseVO) GetTotalDataOk() (*int64, bool)`

GetTotalDataOk returns a tuple with the TotalData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalData

`func (o *ActivityBaseVO) SetTotalData(v int64)`

SetTotalData sets TotalData field to given value.

### HasTotalData

`func (o *ActivityBaseVO) HasTotalData() bool`

HasTotalData returns a boolean if a field has been set.

### GetUpload

`func (o *ActivityBaseVO) GetUpload() int64`

GetUpload returns the Upload field if non-nil, zero value otherwise.

### GetUploadOk

`func (o *ActivityBaseVO) GetUploadOk() (*int64, bool)`

GetUploadOk returns a tuple with the Upload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpload

`func (o *ActivityBaseVO) SetUpload(v int64)`

SetUpload sets Upload field to given value.

### HasUpload

`func (o *ActivityBaseVO) HasUpload() bool`

HasUpload returns a boolean if a field has been set.

### GetWiredCount

`func (o *ActivityBaseVO) GetWiredCount() int64`

GetWiredCount returns the WiredCount field if non-nil, zero value otherwise.

### GetWiredCountOk

`func (o *ActivityBaseVO) GetWiredCountOk() (*int64, bool)`

GetWiredCountOk returns a tuple with the WiredCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWiredCount

`func (o *ActivityBaseVO) SetWiredCount(v int64)`

SetWiredCount sets WiredCount field to given value.

### HasWiredCount

`func (o *ActivityBaseVO) HasWiredCount() bool`

HasWiredCount returns a boolean if a field has been set.

### GetWirelessCount

`func (o *ActivityBaseVO) GetWirelessCount() int64`

GetWirelessCount returns the WirelessCount field if non-nil, zero value otherwise.

### GetWirelessCountOk

`func (o *ActivityBaseVO) GetWirelessCountOk() (*int64, bool)`

GetWirelessCountOk returns a tuple with the WirelessCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWirelessCount

`func (o *ActivityBaseVO) SetWirelessCount(v int64)`

SetWirelessCount sets WirelessCount field to given value.

### HasWirelessCount

`func (o *ActivityBaseVO) HasWirelessCount() bool`

HasWirelessCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


