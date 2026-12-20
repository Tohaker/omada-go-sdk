# ApInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DownloadRate** | Pointer to **int32** | AP download rate, unit: Byte/s. | [optional] 
**LanMultiTraffic** | Pointer to [**ApLanMultiTraffic**](ApLanMultiTraffic.md) | AP LAN multicast and broadcast packet counters. | [optional] 
**Radio2g** | Pointer to [**ApRadioRealtime**](ApRadioRealtime.md) | 2.4 GHz real-time radio statistics. | [optional] 
**Radio5g** | Pointer to [**ApRadioRealtime**](ApRadioRealtime.md) | 5 GHz real-time radio statistics. | [optional] 
**Radio5g2** | Pointer to [**ApRadioRealtime**](ApRadioRealtime.md) | Second 5 GHz real-time radio statistics. | [optional] 
**Radio6g** | Pointer to [**ApRadioRealtime**](ApRadioRealtime.md) | 6 GHz real-time radio statistics. | [optional] 
**UploadRate** | Pointer to **int32** | AP upload rate, unit: Byte/s. | [optional] 

## Methods

### NewApInfo

`func NewApInfo() *ApInfo`

NewApInfo instantiates a new ApInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApInfoWithDefaults

`func NewApInfoWithDefaults() *ApInfo`

NewApInfoWithDefaults instantiates a new ApInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDownloadRate

`func (o *ApInfo) GetDownloadRate() int32`

GetDownloadRate returns the DownloadRate field if non-nil, zero value otherwise.

### GetDownloadRateOk

`func (o *ApInfo) GetDownloadRateOk() (*int32, bool)`

GetDownloadRateOk returns a tuple with the DownloadRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadRate

`func (o *ApInfo) SetDownloadRate(v int32)`

SetDownloadRate sets DownloadRate field to given value.

### HasDownloadRate

`func (o *ApInfo) HasDownloadRate() bool`

HasDownloadRate returns a boolean if a field has been set.

### GetLanMultiTraffic

`func (o *ApInfo) GetLanMultiTraffic() ApLanMultiTraffic`

GetLanMultiTraffic returns the LanMultiTraffic field if non-nil, zero value otherwise.

### GetLanMultiTrafficOk

`func (o *ApInfo) GetLanMultiTrafficOk() (*ApLanMultiTraffic, bool)`

GetLanMultiTrafficOk returns a tuple with the LanMultiTraffic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanMultiTraffic

`func (o *ApInfo) SetLanMultiTraffic(v ApLanMultiTraffic)`

SetLanMultiTraffic sets LanMultiTraffic field to given value.

### HasLanMultiTraffic

`func (o *ApInfo) HasLanMultiTraffic() bool`

HasLanMultiTraffic returns a boolean if a field has been set.

### GetRadio2g

`func (o *ApInfo) GetRadio2g() ApRadioRealtime`

GetRadio2g returns the Radio2g field if non-nil, zero value otherwise.

### GetRadio2gOk

`func (o *ApInfo) GetRadio2gOk() (*ApRadioRealtime, bool)`

GetRadio2gOk returns a tuple with the Radio2g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadio2g

`func (o *ApInfo) SetRadio2g(v ApRadioRealtime)`

SetRadio2g sets Radio2g field to given value.

### HasRadio2g

`func (o *ApInfo) HasRadio2g() bool`

HasRadio2g returns a boolean if a field has been set.

### GetRadio5g

`func (o *ApInfo) GetRadio5g() ApRadioRealtime`

GetRadio5g returns the Radio5g field if non-nil, zero value otherwise.

### GetRadio5gOk

`func (o *ApInfo) GetRadio5gOk() (*ApRadioRealtime, bool)`

GetRadio5gOk returns a tuple with the Radio5g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadio5g

`func (o *ApInfo) SetRadio5g(v ApRadioRealtime)`

SetRadio5g sets Radio5g field to given value.

### HasRadio5g

`func (o *ApInfo) HasRadio5g() bool`

HasRadio5g returns a boolean if a field has been set.

### GetRadio5g2

`func (o *ApInfo) GetRadio5g2() ApRadioRealtime`

GetRadio5g2 returns the Radio5g2 field if non-nil, zero value otherwise.

### GetRadio5g2Ok

`func (o *ApInfo) GetRadio5g2Ok() (*ApRadioRealtime, bool)`

GetRadio5g2Ok returns a tuple with the Radio5g2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadio5g2

`func (o *ApInfo) SetRadio5g2(v ApRadioRealtime)`

SetRadio5g2 sets Radio5g2 field to given value.

### HasRadio5g2

`func (o *ApInfo) HasRadio5g2() bool`

HasRadio5g2 returns a boolean if a field has been set.

### GetRadio6g

`func (o *ApInfo) GetRadio6g() ApRadioRealtime`

GetRadio6g returns the Radio6g field if non-nil, zero value otherwise.

### GetRadio6gOk

`func (o *ApInfo) GetRadio6gOk() (*ApRadioRealtime, bool)`

GetRadio6gOk returns a tuple with the Radio6g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadio6g

`func (o *ApInfo) SetRadio6g(v ApRadioRealtime)`

SetRadio6g sets Radio6g field to given value.

### HasRadio6g

`func (o *ApInfo) HasRadio6g() bool`

HasRadio6g returns a boolean if a field has been set.

### GetUploadRate

`func (o *ApInfo) GetUploadRate() int32`

GetUploadRate returns the UploadRate field if non-nil, zero value otherwise.

### GetUploadRateOk

`func (o *ApInfo) GetUploadRateOk() (*int32, bool)`

GetUploadRateOk returns a tuple with the UploadRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadRate

`func (o *ApInfo) SetUploadRate(v int32)`

SetUploadRate sets UploadRate field to given value.

### HasUploadRate

`func (o *ApInfo) HasUploadRate() bool`

HasUploadRate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


