# ChannelUpgradeResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ControllerChannel** | Pointer to **int32** | Controller Channel | [optional] 
**CurrentChannel** | Pointer to **int32** | Current Channel | [optional] 
**CurrentControllerVer** | Pointer to **string** | Current Controller Version | [optional] 
**UpgradeList** | Pointer to [**[]SoftwareUpdateResponse**](SoftwareUpdateResponse.md) | Upgrade List | [optional] 

## Methods

### NewChannelUpgradeResponse

`func NewChannelUpgradeResponse() *ChannelUpgradeResponse`

NewChannelUpgradeResponse instantiates a new ChannelUpgradeResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChannelUpgradeResponseWithDefaults

`func NewChannelUpgradeResponseWithDefaults() *ChannelUpgradeResponse`

NewChannelUpgradeResponseWithDefaults instantiates a new ChannelUpgradeResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetControllerChannel

`func (o *ChannelUpgradeResponse) GetControllerChannel() int32`

GetControllerChannel returns the ControllerChannel field if non-nil, zero value otherwise.

### GetControllerChannelOk

`func (o *ChannelUpgradeResponse) GetControllerChannelOk() (*int32, bool)`

GetControllerChannelOk returns a tuple with the ControllerChannel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControllerChannel

`func (o *ChannelUpgradeResponse) SetControllerChannel(v int32)`

SetControllerChannel sets ControllerChannel field to given value.

### HasControllerChannel

`func (o *ChannelUpgradeResponse) HasControllerChannel() bool`

HasControllerChannel returns a boolean if a field has been set.

### GetCurrentChannel

`func (o *ChannelUpgradeResponse) GetCurrentChannel() int32`

GetCurrentChannel returns the CurrentChannel field if non-nil, zero value otherwise.

### GetCurrentChannelOk

`func (o *ChannelUpgradeResponse) GetCurrentChannelOk() (*int32, bool)`

GetCurrentChannelOk returns a tuple with the CurrentChannel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentChannel

`func (o *ChannelUpgradeResponse) SetCurrentChannel(v int32)`

SetCurrentChannel sets CurrentChannel field to given value.

### HasCurrentChannel

`func (o *ChannelUpgradeResponse) HasCurrentChannel() bool`

HasCurrentChannel returns a boolean if a field has been set.

### GetCurrentControllerVer

`func (o *ChannelUpgradeResponse) GetCurrentControllerVer() string`

GetCurrentControllerVer returns the CurrentControllerVer field if non-nil, zero value otherwise.

### GetCurrentControllerVerOk

`func (o *ChannelUpgradeResponse) GetCurrentControllerVerOk() (*string, bool)`

GetCurrentControllerVerOk returns a tuple with the CurrentControllerVer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentControllerVer

`func (o *ChannelUpgradeResponse) SetCurrentControllerVer(v string)`

SetCurrentControllerVer sets CurrentControllerVer field to given value.

### HasCurrentControllerVer

`func (o *ChannelUpgradeResponse) HasCurrentControllerVer() bool`

HasCurrentControllerVer returns a boolean if a field has been set.

### GetUpgradeList

`func (o *ChannelUpgradeResponse) GetUpgradeList() []SoftwareUpdateResponse`

GetUpgradeList returns the UpgradeList field if non-nil, zero value otherwise.

### GetUpgradeListOk

`func (o *ChannelUpgradeResponse) GetUpgradeListOk() (*[]SoftwareUpdateResponse, bool)`

GetUpgradeListOk returns a tuple with the UpgradeList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpgradeList

`func (o *ChannelUpgradeResponse) SetUpgradeList(v []SoftwareUpdateResponse)`

SetUpgradeList sets UpgradeList field to given value.

### HasUpgradeList

`func (o *ChannelUpgradeResponse) HasUpgradeList() bool`

HasUpgradeList returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


