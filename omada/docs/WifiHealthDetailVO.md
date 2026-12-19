# WifiHealthDetailVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccessCapacityScoreDetail** | Pointer to [**SubSingleHealthInfoDetailVO**](SubSingleHealthInfoDetailVO.md) | Access capacity score detail info | [optional] 
**AccessTimeScoreDetail** | Pointer to [**SubSingleHealthInfoDetailVO**](SubSingleHealthInfoDetailVO.md) | Access time score detail info | [optional] 
**ChannelInterUtilDetail** | Pointer to [**ChannelInterferenceSubHealthInfoVO**](ChannelInterferenceSubHealthInfoVO.md) | Channel interference rate score detail info | [optional] 
**ChannelUtilScoreDetail** | Pointer to [**SubSingleHealthInfoDetailVO**](SubSingleHealthInfoDetailVO.md) | Channel utilization score detail info | [optional] 
**RssiScoreDetail** | Pointer to [**SubSingleHealthInfoDetailVO**](SubSingleHealthInfoDetailVO.md) | Rssi score detail info | [optional] 
**WifiHealthScore** | Pointer to **int32** | Wifi health score | [optional] 
**WirelessClientQualityDetail** | Pointer to [**OnBoardingTimeSubHealthDetailVO**](OnBoardingTimeSubHealthDetailVO.md) | Wireless client access quality detail info | [optional] 

## Methods

### NewWifiHealthDetailVO

`func NewWifiHealthDetailVO() *WifiHealthDetailVO`

NewWifiHealthDetailVO instantiates a new WifiHealthDetailVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWifiHealthDetailVOWithDefaults

`func NewWifiHealthDetailVOWithDefaults() *WifiHealthDetailVO`

NewWifiHealthDetailVOWithDefaults instantiates a new WifiHealthDetailVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccessCapacityScoreDetail

`func (o *WifiHealthDetailVO) GetAccessCapacityScoreDetail() SubSingleHealthInfoDetailVO`

GetAccessCapacityScoreDetail returns the AccessCapacityScoreDetail field if non-nil, zero value otherwise.

### GetAccessCapacityScoreDetailOk

`func (o *WifiHealthDetailVO) GetAccessCapacityScoreDetailOk() (*SubSingleHealthInfoDetailVO, bool)`

GetAccessCapacityScoreDetailOk returns a tuple with the AccessCapacityScoreDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessCapacityScoreDetail

`func (o *WifiHealthDetailVO) SetAccessCapacityScoreDetail(v SubSingleHealthInfoDetailVO)`

SetAccessCapacityScoreDetail sets AccessCapacityScoreDetail field to given value.

### HasAccessCapacityScoreDetail

`func (o *WifiHealthDetailVO) HasAccessCapacityScoreDetail() bool`

HasAccessCapacityScoreDetail returns a boolean if a field has been set.

### GetAccessTimeScoreDetail

`func (o *WifiHealthDetailVO) GetAccessTimeScoreDetail() SubSingleHealthInfoDetailVO`

GetAccessTimeScoreDetail returns the AccessTimeScoreDetail field if non-nil, zero value otherwise.

### GetAccessTimeScoreDetailOk

`func (o *WifiHealthDetailVO) GetAccessTimeScoreDetailOk() (*SubSingleHealthInfoDetailVO, bool)`

GetAccessTimeScoreDetailOk returns a tuple with the AccessTimeScoreDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessTimeScoreDetail

`func (o *WifiHealthDetailVO) SetAccessTimeScoreDetail(v SubSingleHealthInfoDetailVO)`

SetAccessTimeScoreDetail sets AccessTimeScoreDetail field to given value.

### HasAccessTimeScoreDetail

`func (o *WifiHealthDetailVO) HasAccessTimeScoreDetail() bool`

HasAccessTimeScoreDetail returns a boolean if a field has been set.

### GetChannelInterUtilDetail

`func (o *WifiHealthDetailVO) GetChannelInterUtilDetail() ChannelInterferenceSubHealthInfoVO`

GetChannelInterUtilDetail returns the ChannelInterUtilDetail field if non-nil, zero value otherwise.

### GetChannelInterUtilDetailOk

`func (o *WifiHealthDetailVO) GetChannelInterUtilDetailOk() (*ChannelInterferenceSubHealthInfoVO, bool)`

GetChannelInterUtilDetailOk returns a tuple with the ChannelInterUtilDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelInterUtilDetail

`func (o *WifiHealthDetailVO) SetChannelInterUtilDetail(v ChannelInterferenceSubHealthInfoVO)`

SetChannelInterUtilDetail sets ChannelInterUtilDetail field to given value.

### HasChannelInterUtilDetail

`func (o *WifiHealthDetailVO) HasChannelInterUtilDetail() bool`

HasChannelInterUtilDetail returns a boolean if a field has been set.

### GetChannelUtilScoreDetail

`func (o *WifiHealthDetailVO) GetChannelUtilScoreDetail() SubSingleHealthInfoDetailVO`

GetChannelUtilScoreDetail returns the ChannelUtilScoreDetail field if non-nil, zero value otherwise.

### GetChannelUtilScoreDetailOk

`func (o *WifiHealthDetailVO) GetChannelUtilScoreDetailOk() (*SubSingleHealthInfoDetailVO, bool)`

GetChannelUtilScoreDetailOk returns a tuple with the ChannelUtilScoreDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelUtilScoreDetail

`func (o *WifiHealthDetailVO) SetChannelUtilScoreDetail(v SubSingleHealthInfoDetailVO)`

SetChannelUtilScoreDetail sets ChannelUtilScoreDetail field to given value.

### HasChannelUtilScoreDetail

`func (o *WifiHealthDetailVO) HasChannelUtilScoreDetail() bool`

HasChannelUtilScoreDetail returns a boolean if a field has been set.

### GetRssiScoreDetail

`func (o *WifiHealthDetailVO) GetRssiScoreDetail() SubSingleHealthInfoDetailVO`

GetRssiScoreDetail returns the RssiScoreDetail field if non-nil, zero value otherwise.

### GetRssiScoreDetailOk

`func (o *WifiHealthDetailVO) GetRssiScoreDetailOk() (*SubSingleHealthInfoDetailVO, bool)`

GetRssiScoreDetailOk returns a tuple with the RssiScoreDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRssiScoreDetail

`func (o *WifiHealthDetailVO) SetRssiScoreDetail(v SubSingleHealthInfoDetailVO)`

SetRssiScoreDetail sets RssiScoreDetail field to given value.

### HasRssiScoreDetail

`func (o *WifiHealthDetailVO) HasRssiScoreDetail() bool`

HasRssiScoreDetail returns a boolean if a field has been set.

### GetWifiHealthScore

`func (o *WifiHealthDetailVO) GetWifiHealthScore() int32`

GetWifiHealthScore returns the WifiHealthScore field if non-nil, zero value otherwise.

### GetWifiHealthScoreOk

`func (o *WifiHealthDetailVO) GetWifiHealthScoreOk() (*int32, bool)`

GetWifiHealthScoreOk returns a tuple with the WifiHealthScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWifiHealthScore

`func (o *WifiHealthDetailVO) SetWifiHealthScore(v int32)`

SetWifiHealthScore sets WifiHealthScore field to given value.

### HasWifiHealthScore

`func (o *WifiHealthDetailVO) HasWifiHealthScore() bool`

HasWifiHealthScore returns a boolean if a field has been set.

### GetWirelessClientQualityDetail

`func (o *WifiHealthDetailVO) GetWirelessClientQualityDetail() OnBoardingTimeSubHealthDetailVO`

GetWirelessClientQualityDetail returns the WirelessClientQualityDetail field if non-nil, zero value otherwise.

### GetWirelessClientQualityDetailOk

`func (o *WifiHealthDetailVO) GetWirelessClientQualityDetailOk() (*OnBoardingTimeSubHealthDetailVO, bool)`

GetWirelessClientQualityDetailOk returns a tuple with the WirelessClientQualityDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWirelessClientQualityDetail

`func (o *WifiHealthDetailVO) SetWirelessClientQualityDetail(v OnBoardingTimeSubHealthDetailVO)`

SetWirelessClientQualityDetail sets WirelessClientQualityDetail field to given value.

### HasWirelessClientQualityDetail

`func (o *WifiHealthDetailVO) HasWirelessClientQualityDetail() bool`

HasWirelessClientQualityDetail returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


