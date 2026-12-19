# ServiceDetectionVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InterfaceId** | Pointer to **int32** | Interface ID | [optional] 
**InterfaceType** | Pointer to **int32** | InterfaceType should be a value as follows: 0: WAN; 1: virtual WAN. | [optional] 
**UrlLatencyList** | Pointer to [**[]UrlLatencyVO**](UrlLatencyVO.md) | Service latency detection result list | [optional] 

## Methods

### NewServiceDetectionVO

`func NewServiceDetectionVO() *ServiceDetectionVO`

NewServiceDetectionVO instantiates a new ServiceDetectionVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDetectionVOWithDefaults

`func NewServiceDetectionVOWithDefaults() *ServiceDetectionVO`

NewServiceDetectionVOWithDefaults instantiates a new ServiceDetectionVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterfaceId

`func (o *ServiceDetectionVO) GetInterfaceId() int32`

GetInterfaceId returns the InterfaceId field if non-nil, zero value otherwise.

### GetInterfaceIdOk

`func (o *ServiceDetectionVO) GetInterfaceIdOk() (*int32, bool)`

GetInterfaceIdOk returns a tuple with the InterfaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceId

`func (o *ServiceDetectionVO) SetInterfaceId(v int32)`

SetInterfaceId sets InterfaceId field to given value.

### HasInterfaceId

`func (o *ServiceDetectionVO) HasInterfaceId() bool`

HasInterfaceId returns a boolean if a field has been set.

### GetInterfaceType

`func (o *ServiceDetectionVO) GetInterfaceType() int32`

GetInterfaceType returns the InterfaceType field if non-nil, zero value otherwise.

### GetInterfaceTypeOk

`func (o *ServiceDetectionVO) GetInterfaceTypeOk() (*int32, bool)`

GetInterfaceTypeOk returns a tuple with the InterfaceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceType

`func (o *ServiceDetectionVO) SetInterfaceType(v int32)`

SetInterfaceType sets InterfaceType field to given value.

### HasInterfaceType

`func (o *ServiceDetectionVO) HasInterfaceType() bool`

HasInterfaceType returns a boolean if a field has been set.

### GetUrlLatencyList

`func (o *ServiceDetectionVO) GetUrlLatencyList() []UrlLatencyVO`

GetUrlLatencyList returns the UrlLatencyList field if non-nil, zero value otherwise.

### GetUrlLatencyListOk

`func (o *ServiceDetectionVO) GetUrlLatencyListOk() (*[]UrlLatencyVO, bool)`

GetUrlLatencyListOk returns a tuple with the UrlLatencyList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlLatencyList

`func (o *ServiceDetectionVO) SetUrlLatencyList(v []UrlLatencyVO)`

SetUrlLatencyList sets UrlLatencyList field to given value.

### HasUrlLatencyList

`func (o *ServiceDetectionVO) HasUrlLatencyList() bool`

HasUrlLatencyList returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


