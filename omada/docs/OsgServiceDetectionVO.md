# OsgServiceDetectionVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PortOnlineStatus** | Pointer to [**PortOnlineStatusImgVO**](PortOnlineStatusImgVO.md) | Port online status. | [optional] 
**ServiceDetectionList** | Pointer to [**[]ServiceDetectionVO**](ServiceDetectionVO.md) | Gateway service latency detection result list | [optional] 

## Methods

### NewOsgServiceDetectionVO

`func NewOsgServiceDetectionVO() *OsgServiceDetectionVO`

NewOsgServiceDetectionVO instantiates a new OsgServiceDetectionVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOsgServiceDetectionVOWithDefaults

`func NewOsgServiceDetectionVOWithDefaults() *OsgServiceDetectionVO`

NewOsgServiceDetectionVOWithDefaults instantiates a new OsgServiceDetectionVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPortOnlineStatus

`func (o *OsgServiceDetectionVO) GetPortOnlineStatus() PortOnlineStatusImgVO`

GetPortOnlineStatus returns the PortOnlineStatus field if non-nil, zero value otherwise.

### GetPortOnlineStatusOk

`func (o *OsgServiceDetectionVO) GetPortOnlineStatusOk() (*PortOnlineStatusImgVO, bool)`

GetPortOnlineStatusOk returns a tuple with the PortOnlineStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortOnlineStatus

`func (o *OsgServiceDetectionVO) SetPortOnlineStatus(v PortOnlineStatusImgVO)`

SetPortOnlineStatus sets PortOnlineStatus field to given value.

### HasPortOnlineStatus

`func (o *OsgServiceDetectionVO) HasPortOnlineStatus() bool`

HasPortOnlineStatus returns a boolean if a field has been set.

### GetServiceDetectionList

`func (o *OsgServiceDetectionVO) GetServiceDetectionList() []ServiceDetectionVO`

GetServiceDetectionList returns the ServiceDetectionList field if non-nil, zero value otherwise.

### GetServiceDetectionListOk

`func (o *OsgServiceDetectionVO) GetServiceDetectionListOk() (*[]ServiceDetectionVO, bool)`

GetServiceDetectionListOk returns a tuple with the ServiceDetectionList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceDetectionList

`func (o *OsgServiceDetectionVO) SetServiceDetectionList(v []ServiceDetectionVO)`

SetServiceDetectionList sets ServiceDetectionList field to given value.

### HasServiceDetectionList

`func (o *OsgServiceDetectionVO) HasServiceDetectionList() bool`

HasServiceDetectionList returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


